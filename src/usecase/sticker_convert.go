package usecase

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"mime/multipart"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	pkgError "github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/error"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/disintegration/imaging"
	"github.com/sirupsen/logrus"
	"github.com/valyala/fasthttp"
)

// Static sticker pack members should stay at or below WhatsApp's 100 KiB
// static sticker guideline; conversion steps quality down to reach it and
// rejects anything still above the 1 MiB hard cap.
const (
	maxStaticPackStickerBytes = 100 * 1024
	maxPackStickerBytes       = 1024 * 1024
)

// convertStickerInput converts one sticker source file to WebP sticker bytes.
// Animated sources (multi-frame GIF, animated WebP) keep their animation;
// still sources are fitted inside 512x512. With padSquare the still result is
// centered on a transparent 512x512 canvas, as sticker pack members require.
func convertStickerInput(ctx context.Context, dir, inputPath string, padSquare bool) (webp []byte, animated bool, width, height int, err error) {
	animatedBytes, err := animatedStickerBytes(ctx, inputPath)
	if err != nil {
		return nil, false, 0, 0, err
	}
	if animatedBytes != nil {
		return animatedBytes, true, stickerMaxEdge, stickerMaxEdge, nil
	}
	webp, width, height, err = staticStickerWebP(ctx, dir, inputPath, padSquare)
	return webp, false, width, height, err
}

// staticStickerWebP converts a still sticker source to WebP bytes at the
// fitted size, or on a square 512x512 canvas when padSquare is set.
func staticStickerWebP(ctx context.Context, dir, inputPath string, padSquare bool) ([]byte, int, int, error) {
	srcImage, err := decodeStickerStillImage(ctx, dir, inputPath)
	if err != nil {
		return nil, 0, 0, err
	}

	// Fit inside 512x512. Both edges are capped; a narrow source is not
	// stretched by deriving an unbounded height from a fixed width.
	srcImage = utils.FitBox(srcImage, stickerMaxEdge, stickerMaxEdge)
	if padSquare {
		srcImage = padImageSquare(srcImage, stickerMaxEdge)
	}

	pngPath := filepath.Join(dir, "temp.png")
	if err := imaging.Save(srcImage, pngPath); err != nil {
		return nil, 0, 0, pkgError.InternalServerError(fmt.Sprintf("failed to save temporary PNG: %v", err))
	}

	qualities := []int{60}
	if padSquare {
		qualities = []int{60, 40, 25}
	}
	var webp []byte
	for _, quality := range qualities {
		webp, err = convertPNGToWebP(ctx, pngPath, filepath.Join(dir, "sticker.webp"), quality)
		if err != nil {
			return nil, 0, 0, err
		}
		if !padSquare || len(webp) <= maxStaticPackStickerBytes {
			break
		}
	}
	if padSquare && len(webp) > maxPackStickerBytes {
		return nil, 0, 0, pkgError.ValidationError(fmt.Sprintf("sticker exceeds the 1MB size limit after conversion (%d bytes)", len(webp)))
	}
	return webp, srcImage.Bounds().Dx(), srcImage.Bounds().Dy(), nil
}

// decodeStickerStillImage decodes a still sticker source. Header dimensions
// are checked before the raster is allocated. Animated WebP, which the still
// decoder cannot read, falls back to its first frame via webpmux + dwebp.
func decodeStickerStillImage(ctx context.Context, dir, path string) (image.Image, error) {
	srcImage, err := openStickerImage(path)
	if err == nil {
		return srcImage, nil
	}
	if errors.Is(err, utils.ErrImageTooLarge) {
		return nil, pkgError.InternalServerError(fmt.Sprintf("sticker image exceeds pixel budget: %v", err))
	}
	logrus.Warnf("sticker decode failed for %s: %v. Trying animated WebP fallback...", path, err)

	fallbackPngPath := filepath.Join(dir, "fallback.png")
	convertCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if convertCtx.Err() != nil {
		return nil, pkgError.InternalServerError("request cancelled during sticker processing")
	}

	conversionSuccess := false
	if _, lookErr := exec.LookPath("webpmux"); lookErr == nil {
		if _, lookErr := exec.LookPath("dwebp"); lookErr == nil {
			logrus.Info("Trying webpmux to extract first frame from animated WebP...")
			extractedFramePath := filepath.Join(dir, "frame.webp")
			cmdWebpmux := exec.CommandContext(convertCtx, "webpmux", "-get", "frame", "1", path, "-o", extractedFramePath)
			var stderrWebpmux bytes.Buffer
			cmdWebpmux.Stderr = &stderrWebpmux
			if errWebpmux := cmdWebpmux.Run(); errWebpmux == nil {
				cmdDwebp := exec.CommandContext(convertCtx, "dwebp", extractedFramePath, "-o", fallbackPngPath)
				var stderrDwebp bytes.Buffer
				cmdDwebp.Stderr = &stderrDwebp
				if errDwebp := cmdDwebp.Run(); errDwebp == nil {
					conversionSuccess = true
					logrus.Info("webpmux + dwebp conversion successful for animated WebP")
				} else {
					logrus.Errorf("dwebp failed on extracted frame: %v, stderr: %s", errDwebp, stderrDwebp.String())
				}
			} else {
				logrus.Errorf("webpmux frame extraction failed: %v, stderr: %s", errWebpmux, stderrWebpmux.String())
			}
		}
	}

	if !conversionSuccess {
		return nil, pkgError.InternalServerError(fmt.Sprintf("failed to open image for sticker conversion: %v (animated WebP requires webpmux and dwebp tools)", err))
	}

	srcImage, err = openStickerImage(fallbackPngPath)
	if err != nil {
		return nil, pkgError.InternalServerError(fmt.Sprintf("failed to open fallback PNG image: %v", err))
	}
	logrus.Info("Fallback conversion successful")
	return srcImage, nil
}

// convertPNGToWebP encodes a PNG file as WebP with ffmpeg, falling back to
// cwebp, at the given quality (0-100).
func convertPNGToWebP(ctx context.Context, pngPath, webpPath string, quality int) ([]byte, error) {
	convCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	var convertCmd *exec.Cmd
	if _, err := exec.LookPath("ffmpeg"); err == nil {
		convertCmd = exec.CommandContext(convCtx, "ffmpeg", buildStickerWebPFFmpegArgsQuality(pngPath, webpPath, quality)...)
	} else if _, err := exec.LookPath("cwebp"); err == nil {
		convertCmd = exec.CommandContext(convCtx, "cwebp", "-q", strconv.Itoa(quality), "-o", webpPath, pngPath)
	} else {
		return nil, pkgError.InternalServerError("neither ffmpeg nor cwebp is installed for WebP conversion")
	}

	var stderr bytes.Buffer
	convertCmd.Stderr = &stderr
	if err := convertCmd.Run(); err != nil {
		return nil, pkgError.InternalServerError(fmt.Sprintf("failed to convert sticker to WebP: %v, stderr: %s", err, stderr.String()))
	}

	webp, err := os.ReadFile(webpPath)
	if err != nil {
		return nil, pkgError.InternalServerError(fmt.Sprintf("failed to read WebP sticker: %v", err))
	}
	return webp, nil
}

// padImageSquare centers src on a transparent size x size canvas. A source
// already at that size is returned unchanged.
func padImageSquare(src image.Image, size int) image.Image {
	if src.Bounds().Dx() == size && src.Bounds().Dy() == size {
		return src
	}
	return imaging.PasteCenter(imaging.New(size, size, color.Transparent), src)
}

// saveStickerSource stages one sticker source (uploaded file or remote URL)
// at path for conversion.
func saveStickerSource(ctx context.Context, file *multipart.FileHeader, sourceURL, path string) error {
	if sourceURL != "" {
		data, _, err := utils.DownloadStickerFromURL(ctx, sourceURL)
		if err != nil {
			return pkgError.InternalServerError(fmt.Sprintf("failed to download sticker from URL: %v", err))
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			return pkgError.InternalServerError(fmt.Sprintf("failed to write downloaded sticker: %v", err))
		}
		return nil
	}
	if file == nil {
		return pkgError.InternalServerError("sticker source is missing")
	}
	if err := fasthttp.SaveMultipartFile(file, path); err != nil {
		return pkgError.InternalServerError(fmt.Sprintf("failed to save sticker upload: %v", err))
	}
	return nil
}
