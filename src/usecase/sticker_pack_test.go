package usecase

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	domainSend "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/send"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/whatsapp"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/stretchr/testify/require"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"golang.org/x/image/webp"
)

func stickerPackPNG(t *testing.T, width, height int, fill color.Color) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.Set(x, y, fill)
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func stickerPackUpload(t *testing.T, filename string, data []byte) *multipart.FileHeader {
	t.Helper()
	header, cleanup, err := utils.NewMultipartFile("stickers", filename, "image/png", bytes.NewReader(data))
	require.NoError(t, err)
	t.Cleanup(cleanup)
	return header
}

func TestBuildStickerPackZip(t *testing.T) {
	stickers := []packSticker{
		{webp: []byte("webp-one"), emojis: []string{"🔥"}},
		{webp: []byte("webp-two-two"), animated: true, emojis: []string{"✨"}},
	}
	tray := []byte("tray-png-bytes")
	built, err := buildStickerPackZip("pack-1", stickers, tray)
	require.NoError(t, err)
	require.Equal(t, "pack-1.png", built.trayIconFileName)
	require.Equal(t, uint64(len(built.zipBytes)), built.packSize)

	// File names carry the sticker SHA-256 the way WhatsApp clients name
	// pack members: base64 hash with "/" replaced by "-".
	for i, sticker := range stickers {
		name := built.fileNames[i]
		encoded := name[:len(name)-len(".webp")]
		hash, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(encoded, "-", "/"))
		require.NoError(t, err)
		sum := sha256.Sum256(sticker.webp)
		require.Equal(t, sum[:], hash)
	}

	reader, err := zip.NewReader(bytes.NewReader(built.zipBytes), int64(len(built.zipBytes)))
	require.NoError(t, err)
	require.Len(t, reader.File, 3)
	wantContents := [][]byte{stickers[0].webp, stickers[1].webp, tray}
	for i, file := range reader.File {
		require.Equal(t, uint16(zip.Deflate), file.Method)
		rc, err := file.Open()
		require.NoError(t, err)
		content, err := io.ReadAll(rc)
		require.NoError(t, err)
		require.NoError(t, rc.Close())
		require.Equal(t, wantContents[i], content)
	}
	require.Equal(t, built.fileNames[0], reader.File[0].Name)
	require.Equal(t, built.trayIconFileName, reader.File[2].Name)
}

func TestInjectWebPEXIF(t *testing.T) {
	exif, err := buildStickerEXIF("pack-9", "Cats", "Me")
	require.NoError(t, err)
	require.Equal(t, []byte{'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x41, 0x57, 7, 0}, exif[:14])
	require.Contains(t, string(exif), `"sticker-pack-id":"pack-9"`)

	makeWebP := func(chunks ...[]byte) []byte {
		var buf bytes.Buffer
		buf.WriteString("RIFF\x00\x00\x00\x00WEBP")
		for _, c := range chunks {
			buf.Write(c)
		}
		out := buf.Bytes()
		out[4] = byte(len(out) - 8)
		return out
	}
	chunk := func(fourcc string, data []byte) []byte {
		out := append([]byte(fourcc), byte(len(data)), 0, 0, 0)
		out = append(out, data...)
		if len(data)%2 == 1 {
			out = append(out, 0)
		}
		return out
	}
	vp8x := chunk("VP8X", []byte{0x10, 0, 0, 0, 0xff, 0x01, 0x00, 0xff, 0x01, 0x00})
	vp8 := chunk("VP8 ", []byte{1, 2, 3, 4})

	injected, err := injectWebPEXIF(makeWebP(vp8x, vp8), exif)
	require.NoError(t, err)
	require.Equal(t, byte(0x18), injected[20], "alpha + EXIF flags")
	require.Contains(t, string(injected), "EXIF")
	require.Contains(t, string(injected), `"sticker-pack-id":"pack-9"`)
	require.Equal(t, len(injected)-8, int(injected[4])|int(injected[5])<<8|int(injected[6])<<16|int(injected[7])<<24)

	// Re-injecting replaces the EXIF chunk instead of duplicating it.
	again, err := injectWebPEXIF(injected, exif)
	require.NoError(t, err)
	require.Equal(t, len(injected), len(again))

	// A simple VP8 file without VP8X gains one.
	plain, err := injectWebPEXIF(makeWebP(vp8), exif)
	require.NoError(t, err)
	require.Equal(t, "VP8X", string(plain[12:16]))
	require.Equal(t, byte(0x08), plain[20])

	_, err = injectWebPEXIF([]byte("not a webp"), exif)
	require.Error(t, err)
}

func TestStickerPackTrayAndThumbnail(t *testing.T) {
	cover := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	for y := range 100 {
		for x := range 200 {
			cover.Set(x, y, color.NRGBA{R: 255, A: 255})
		}
	}

	tray, err := stickerPackTrayPNG(cover)
	require.NoError(t, err)
	trayImg, err := png.Decode(bytes.NewReader(tray))
	require.NoError(t, err)
	require.Equal(t, stickerPackTraySize, trayImg.Bounds().Dx())
	require.Equal(t, stickerPackTraySize, trayImg.Bounds().Dy())
	// The letterbox padding stays transparent.
	_, _, _, alpha := trayImg.At(48, 2).RGBA()
	require.Zero(t, alpha)

	thumb, err := stickerPackThumbnailJPEG(cover)
	require.NoError(t, err)
	thumbImg, err := jpeg.Decode(bytes.NewReader(thumb))
	require.NoError(t, err)
	require.Equal(t, stickerPackThumbnailSize, thumbImg.Bounds().Dx())
	require.Equal(t, stickerPackThumbnailSize, thumbImg.Bounds().Dy())
}

type stickerPackCapture struct {
	mediaType whatsmeow.MediaType
	zipBytes  []byte
	msg       *waE2E.Message
}

func newStickerPackService(t *testing.T, capture *stickerPackCapture) serviceSend {
	t.Helper()
	old := config.PathSendItems
	config.PathSendItems = t.TempDir()
	t.Cleanup(func() { config.PathSendItems = old })

	fixture := newScopeFixture(t)
	return serviceSend{
		chatStorageRepo: fixture.repo,
		validateRecipient: func(_ *whatsmeow.Client, phone string) (types.JID, error) {
			return utils.ParseJID(phone)
		},
		uploadMediaFn: func(_ context.Context, _ *whatsmeow.Client, mediaType whatsmeow.MediaType, data []byte, _ types.JID) (whatsmeow.UploadResponse, error) {
			capture.mediaType = mediaType
			capture.zipBytes = append([]byte(nil), data...)
			sum := sha256.Sum256(data)
			return whatsmeow.UploadResponse{
				URL: "https://example.com/pack.enc", DirectPath: "/v/pack.enc",
				MediaKey: bytes.Repeat([]byte{7}, 32), FileSHA256: sum[:],
				FileEncSHA256: bytes.Repeat([]byte{9}, 32), FileLength: uint64(len(data)),
			}, nil
		},
		uploadStickerPackThumbnailFn: func(_ context.Context, _ *whatsmeow.Client, thumbnail, _ []byte, _ types.JID) (whatsmeow.UploadResponse, error) {
			sum := sha256.Sum256(thumbnail)
			return whatsmeow.UploadResponse{
				DirectPath: "/v/thumb.enc", FileSHA256: sum[:],
				FileEncSHA256: bytes.Repeat([]byte{3}, 32), FileLength: uint64(len(thumbnail)),
			}, nil
		},
		sendMessage: func(_ *whatsmeow.Client, _ context.Context, to types.JID, msg *waE2E.Message, _ ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
			capture.msg = msg
			return whatsmeow.SendResponse{ID: "pack-msg-1", Chat: to, Timestamp: time.Now()}, nil
		},
	}
}

func TestSendStickerPack(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	t.Cleanup(utils.AllowUntrustedLoopbackForTest())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(stickerPackPNG(t, 80, 80, color.NRGBA{G: 255, A: 255}))
	}))
	defer server.Close()

	capture := &stickerPackCapture{}
	service := newStickerPackService(t, capture)
	coverURL := server.URL + "/cover.png"
	response, err := service.SendStickerPack(scopeContext(scopeDeviceA), domainSend.StickerPackRequest{
		BaseRequest: domainSend.BaseRequest{Phone: "628123456789"},
		Name:        "Cats", Publisher: "Me", Description: "Cat stickers", Caption: "new pack",
		PackID: "test-pack",
		Stickers: []*multipart.FileHeader{
			stickerPackUpload(t, "one.png", stickerPackPNG(t, 120, 90, color.NRGBA{R: 255, A: 255})),
			stickerPackUpload(t, "two.png", stickerPackPNG(t, 90, 120, color.NRGBA{B: 255, A: 255})),
		},
		StickerURLs: []string{server.URL + "/three.png"},
		CoverURL:    &coverURL,
		Emojis:      [][]string{{"🔥"}},
	})
	require.NoError(t, err)
	require.Equal(t, "pack-msg-1", response.MessageID)
	require.Equal(t, "test-pack", response.StickerPackID)
	require.Equal(t, 3, response.StickerCount)
	require.Equal(t, whatsmeow.MediaStickerPack, capture.mediaType)

	pack := capture.msg.GetStickerPackMessage()
	require.NotNil(t, pack)
	require.Equal(t, "test-pack", pack.GetStickerPackID())
	require.Equal(t, "Cats", pack.GetName())
	require.Equal(t, "Me", pack.GetPublisher())
	require.Equal(t, "Cat stickers", pack.GetPackDescription())
	require.Equal(t, "new pack", pack.GetCaption())
	require.Equal(t, waE2E.StickerPackMessage_USER_CREATED, pack.GetStickerPackOrigin())
	require.Equal(t, "test-pack.png", pack.GetTrayIconFileName())
	require.Equal(t, uint64(len(capture.zipBytes)), pack.GetFileLength())
	require.Len(t, pack.GetStickers(), 3)
	require.Equal(t, []string{"🔥"}, pack.GetStickers()[0].GetEmojis())
	require.Equal(t, []string{defaultStickerEmoji}, pack.GetStickers()[1].GetEmojis())
	for _, sticker := range pack.GetStickers() {
		require.False(t, sticker.GetIsAnimated())
		require.Equal(t, "image/webp", sticker.GetMimetype())
	}

	reader, err := zip.NewReader(bytes.NewReader(capture.zipBytes), int64(len(capture.zipBytes)))
	require.NoError(t, err)
	require.Len(t, reader.File, 4)
	for i, file := range reader.File {
		rc, err := file.Open()
		require.NoError(t, err)
		content, err := io.ReadAll(rc)
		require.NoError(t, err)
		require.NoError(t, rc.Close())
		if i < 3 {
			require.Equal(t, pack.GetStickers()[i].GetFileName(), file.Name)
			cfg, err := webp.DecodeConfig(bytes.NewReader(content))
			require.NoError(t, err)
			require.Equal(t, 512, cfg.Width)
			require.Equal(t, 512, cfg.Height)
			// Every pack member carries the pack EXIF metadata clients
			// register stickers by, with the VP8X EXIF flag set.
			require.Contains(t, string(content), `"sticker-pack-id":"test-pack"`)
			require.Contains(t, string(content), `"sticker-pack-name":"Cats"`)
			require.Contains(t, string(content), `"sticker-pack-publisher":"Me"`)
			require.Contains(t, string(content), `"is-from-user-created-pack":1`)
			require.Equal(t, byte(0x08), content[20]&0x08)
			// The file name is the dash-base64 SHA-256 of the final bytes.
			sum := sha256.Sum256(content)
			require.Equal(t, strings.ReplaceAll(base64.StdEncoding.EncodeToString(sum[:]), "/", "-")+".webp", file.Name)
		} else {
			require.Equal(t, "test-pack.png", file.Name)
			trayImg, err := png.Decode(bytes.NewReader(content))
			require.NoError(t, err)
			require.Equal(t, stickerPackTraySize, trayImg.Bounds().Dx())
		}
	}
	require.Equal(t, uint64(len(capture.zipBytes)), pack.GetStickerPackSize())
}

func TestSendStickerPackThumbnailSeam(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	capture := &stickerPackCapture{}
	service := newStickerPackService(t, capture)
	var thumbBytes []byte
	var thumbKey []byte
	service.uploadStickerPackThumbnailFn = func(_ context.Context, _ *whatsmeow.Client, thumbnail, mediaKey []byte, _ types.JID) (whatsmeow.UploadResponse, error) {
		thumbBytes = append([]byte(nil), thumbnail...)
		thumbKey = append([]byte(nil), mediaKey...)
		sum := sha256.Sum256(thumbnail)
		return whatsmeow.UploadResponse{
			DirectPath: "/v/thumb.enc", FileSHA256: sum[:], FileEncSHA256: bytes.Repeat([]byte{3}, 32),
		}, nil
	}

	_, err := service.SendStickerPack(scopeContext(scopeDeviceA), domainSend.StickerPackRequest{
		BaseRequest: domainSend.BaseRequest{Phone: "628123456789"},
		Name:        "Cats", PackID: "thumb-pack",
		Stickers: []*multipart.FileHeader{
			stickerPackUpload(t, "one.png", stickerPackPNG(t, 64, 64, color.NRGBA{R: 255, A: 255})),
		},
	})
	require.NoError(t, err)

	pack := capture.msg.GetStickerPackMessage()
	require.NotNil(t, pack)
	require.Equal(t, "/v/thumb.enc", pack.GetThumbnailDirectPath())
	require.Equal(t, uint32(stickerPackThumbnailSize), pack.GetThumbnailWidth())
	require.Equal(t, uint32(stickerPackThumbnailSize), pack.GetThumbnailHeight())
	require.Equal(t, pack.GetMediaKey(), thumbKey, "thumbnail must reuse the pack media key")
	sum := sha256.Sum256(thumbBytes)
	require.Equal(t, base64.StdEncoding.EncodeToString([]byte(hex.EncodeToString(sum[:]))), pack.GetImageDataHash())
	thumbImg, err := jpeg.Decode(bytes.NewReader(thumbBytes))
	require.NoError(t, err)
	require.Equal(t, stickerPackThumbnailSize, thumbImg.Bounds().Dx())
}

func TestSendStickerPackAnimatedGIF(t *testing.T) {
	for name, env := range map[string]string{"ffmpeg": ffmpegPathEnv, "webpmux": webpmuxPathEnv} {
		path, err := exec.LookPath(name)
		if err != nil {
			t.Skipf("%s is required for the animated pack test", name)
		}
		t.Setenv(env, path)
	}
	capture := &stickerPackCapture{}
	service := newStickerPackService(t, capture)
	header, cleanup, err := utils.NewMultipartFile("stickers", "anim.gif", "image/gif", bytes.NewReader(stickerGIF(t, 8, 18, 37)))
	require.NoError(t, err)
	t.Cleanup(cleanup)

	_, err = service.SendStickerPack(scopeContext(scopeDeviceA), domainSend.StickerPackRequest{
		BaseRequest: domainSend.BaseRequest{Phone: "628123456789"},
		Name:        "Animated", PackID: "anim-pack",
		Stickers: []*multipart.FileHeader{header},
	})
	require.NoError(t, err)
	pack := capture.msg.GetStickerPackMessage()
	require.NotNil(t, pack)
	require.Len(t, pack.GetStickers(), 1)
	require.True(t, pack.GetStickers()[0].GetIsAnimated())
}

type stickerPackScheduleStub struct {
	domainSend.ISendUsecase
	dispatched *domainSend.StickerPackRequest
	stickers   [][]byte
	cover      []byte
}

func (s *stickerPackScheduleStub) SendStickerPack(_ context.Context, req domainSend.StickerPackRequest) (domainSend.GenericResponse, error) {
	s.dispatched = &req
	for _, sticker := range req.Stickers {
		content, err := utils.ReadMultipartFile(sticker)
		if err != nil {
			return domainSend.GenericResponse{}, err
		}
		s.stickers = append(s.stickers, content)
	}
	if req.Cover != nil {
		content, err := utils.ReadMultipartFile(req.Cover)
		if err != nil {
			return domainSend.GenericResponse{}, err
		}
		s.cover = content
	}
	return domainSend.GenericResponse{}, nil
}

func TestScheduledStickerPackDispatch(t *testing.T) {
	repo := &scheduleRepoStub{}
	base := &stickerPackScheduleStub{}
	scheduler := NewScheduleService(repo, base, nil, t.TempDir())
	scheduler.now = func() time.Time { return scheduleTestNow }
	ctx := whatsapp.ContextWithDevice(t.Context(), whatsapp.NewDeviceInstance("slot-a", nil, nil))

	one := stickerPackPNG(t, 16, 16, color.NRGBA{R: 255, A: 255})
	two := stickerPackPNG(t, 16, 16, color.NRGBA{G: 255, A: 255})
	cover := stickerPackPNG(t, 16, 16, color.NRGBA{B: 255, A: 255})
	_, err := NewScheduledSendService(base, scheduler).SendStickerPack(ctx, domainSend.StickerPackRequest{
		BaseRequest: domainSend.BaseRequest{
			Phone: "628123456789",
			ScheduleOptions: domainSend.ScheduleOptions{
				ScheduledAt: scheduleTestNow.Add(time.Hour).Format(time.RFC3339),
				Timezone:    "UTC",
			},
		},
		Name: "Cats", PackID: "sched-pack",
		Stickers: []*multipart.FileHeader{
			stickerPackUpload(t, "one.png", one),
			stickerPackUpload(t, "two.png", two),
		},
		StickerURLs: []string{"https://example.com/three.png"},
		Cover:       stickerPackUpload(t, "cover.png", cover),
		Emojis:      [][]string{{"🔥"}},
	})
	require.NoError(t, err)
	require.NotNil(t, repo.created)
	require.Equal(t, "sticker_pack", repo.created.MessageType)
	require.Equal(t, "Cats", repo.created.Summary)

	_, err = scheduler.dispatch(ctx, repo.created)
	require.NoError(t, err)
	require.NotNil(t, base.dispatched)
	require.Equal(t, "Cats", base.dispatched.Name)
	require.Equal(t, "sched-pack", base.dispatched.PackID)
	require.Equal(t, []string{"https://example.com/three.png"}, base.dispatched.StickerURLs)
	require.Equal(t, [][]string{{"🔥"}}, base.dispatched.Emojis)
	require.Equal(t, [][]byte{one, two}, base.stickers)
	require.Equal(t, cover, base.cover)
}
