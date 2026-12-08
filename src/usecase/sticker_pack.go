package usecase

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	domainSend "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/send"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/whatsapp"
	pkgError "github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/error"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/utils"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/validations"
	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// Sticker pack wire format, verified against the whatsmeow version pinned in
// go.mod (proto/waE2E StickerPackMessage and StickerPackMessage_Sticker,
// download.go MediaStickerPack "WhatsApp Sticker Pack Keys" / MMS type
// "sticker-pack") and a working pack captured from a WhatsApp client
// (2026-12-08): the pack archive is a deflated ZIP holding one WebP per
// sticker plus the tray icon, sticker file names are the base64 SHA-256 of
// the sticker bytes with "/" replaced by "-", and stickerPackSize is the
// archive length. An earlier stored-ZIP variant with index-prefixed,
// URL-escaped names was rejected by WhatsApp clients (blank sticker tiles,
// pack cannot be added).
const (
	stickerPackTraySize      = 96
	stickerPackThumbnailSize = 252

	defaultStickerPackName = "Sticker Pack"
	defaultStickerEmoji    = "✨"
)

// stickerPackThumbnailUpload uploads the pack thumbnail under the
// "WhatsApp Sticker Pack Thumbnail Keys" HKDF info (MMS type
// "thumbnail-sticker-pack"). Chat packs encrypt the thumbnail with the pack
// media key, which is how WhatsApp clients derive the thumbnail keys from
// StickerPackMessage.MediaKey; newsletter packs upload it unencrypted like
// other newsletter media. The default implementation uses the patched
// whatsmeow UploadWithMediaKey / UploadNewsletter; the field stays a seam so
// tests can stub the upload.
type stickerPackThumbnailUpload func(ctx context.Context, client *whatsmeow.Client, thumbnail []byte, mediaKey []byte, recipient types.JID) (whatsmeow.UploadResponse, error)

func uploadStickerPackThumbnailDefault(ctx context.Context, client *whatsmeow.Client, thumbnail []byte, mediaKey []byte, recipient types.JID) (whatsmeow.UploadResponse, error) {
	if recipient.Server == types.NewsletterServer {
		// WhatsApp's media servers reject the "newsletter-thumbnail-sticker-pack"
		// MMS type (HTTP 500); newsletter thumbnails upload as plain newsletter
		// image media, and clients fetch them by direct path like other
		// newsletter media.
		return client.UploadNewsletter(ctx, thumbnail, whatsmeow.MediaImage)
	}
	return client.UploadWithMediaKey(ctx, thumbnail, whatsmeow.MediaStickerPackThumbnail, mediaKey)
}

// packSticker is one converted sticker ready for the pack archive.
type packSticker struct {
	webp               []byte
	animated           bool
	emojis             []string
	accessibilityLabel string
}

// stickerPackFileName names a pack member the way WhatsApp clients do: the
// base64 SHA-256 of its WebP bytes with "/" replaced by "-" so the name is
// safe as a file name. Clients recompute this name from the sticker bytes
// and reject packs whose names do not match.
func stickerPackFileName(webp []byte) string {
	sum := sha256.Sum256(webp)
	return strings.ReplaceAll(base64.StdEncoding.EncodeToString(sum[:]), "/", "-") + ".webp"
}

// stickerEXIFMetadata is the JSON WhatsApp stores in a sticker's WebP EXIF
// chunk (TIFF tag 0x5741). Clients register pack stickers by the pack ID in
// this metadata, so every pack member must carry it with the pack's ID.
type stickerEXIFMetadata struct {
	PackID                string `json:"sticker-pack-id"`
	PackName              string `json:"sticker-pack-name"`
	Publisher             string `json:"sticker-pack-publisher"`
	IsFromUserCreatedPack int    `json:"is-from-user-created-pack"`
}

// buildStickerEXIF renders the EXIF payload client-built stickers carry: a
// little-endian TIFF header with a single 0x5741 entry whose value is the
// metadata JSON at offset 22.
func buildStickerEXIF(packID, name, publisher string) ([]byte, error) {
	payload, err := json.Marshal(stickerEXIFMetadata{
		PackID: packID, PackName: name, Publisher: publisher, IsFromUserCreatedPack: 1,
	})
	if err != nil {
		return nil, pkgError.InternalServerError(fmt.Sprintf("failed to encode sticker EXIF metadata: %v", err))
	}
	exif := make([]byte, 0, 22+len(payload))
	exif = append(exif, 'I', 'I', 42, 0, 8, 0, 0, 0) // TIFF header, first IFD at 8
	exif = append(exif, 1, 0)                        // one IFD entry
	exif = append(exif, 0x41, 0x57, 7, 0)            // tag 0x5741, type undefined
	exif = binary.LittleEndian.AppendUint32(exif, uint32(len(payload)))
	exif = binary.LittleEndian.AppendUint32(exif, 22) // value offset
	exif = append(exif, payload...)
	return exif, nil
}

// injectWebPEXIF returns webp with the EXIF chunk set to exif, replacing any
// existing EXIF chunk and setting the VP8X EXIF flag. Pack stickers are
// 512x512; a synthesized VP8X (for simple VP8/VP8L files without one) uses
// that canvas and carries the alpha/animation flags the chunks imply.
func injectWebPEXIF(webp, exif []byte) ([]byte, error) {
	if len(webp) < 12 || string(webp[:4]) != "RIFF" || string(webp[8:12]) != "WEBP" {
		return nil, pkgError.InternalServerError("sticker is not a WebP file")
	}
	type chunk struct {
		fourcc string
		data   []byte
	}
	var chunks []chunk
	hasAlpha, hasAnim := false, false
	vp8xIndex := -1
	for offset := 12; offset+8 <= len(webp); {
		fourcc := string(webp[offset : offset+4])
		size := int(binary.LittleEndian.Uint32(webp[offset+4 : offset+8]))
		if size < 0 || offset+8+size > len(webp) {
			return nil, pkgError.InternalServerError("sticker WebP chunk is truncated")
		}
		data := webp[offset+8 : offset+8+size]
		switch fourcc {
		case "EXIF":
			// replaced below
		case "VP8X":
			vp8xIndex = len(chunks)
			chunks = append(chunks, chunk{fourcc, append([]byte(nil), data...)})
		case "ALPH":
			hasAlpha = true
			chunks = append(chunks, chunk{fourcc, data})
		case "ANIM", "ANMF":
			hasAnim = true
			chunks = append(chunks, chunk{fourcc, data})
		default:
			chunks = append(chunks, chunk{fourcc, data})
		}
		offset += 8 + size
		if size%2 == 1 {
			offset++
		}
	}
	if vp8xIndex >= 0 {
		if len(chunks[vp8xIndex].data) < 10 {
			return nil, pkgError.InternalServerError("sticker WebP VP8X chunk is truncated")
		}
		chunks[vp8xIndex].data[0] |= 0x08 // EXIF flag
	} else {
		flags := byte(0x08)
		if hasAlpha {
			flags |= 0x10
		}
		if hasAnim {
			flags |= 0x02
		}
		vp8x := []byte{flags, 0, 0, 0, 0xff, 0x01, 0x00, 0xff, 0x01, 0x00} // 512x512 canvas
		chunks = append([]chunk{{"VP8X", vp8x}}, chunks...)
	}
	chunks = append(chunks, chunk{"EXIF", exif})

	var out bytes.Buffer
	out.WriteString("RIFF")
	out.Write([]byte{0, 0, 0, 0}) // RIFF size, patched below
	out.WriteString("WEBP")
	for _, c := range chunks {
		out.WriteString(c.fourcc)
		_ = binary.Write(&out, binary.LittleEndian, uint32(len(c.data)))
		out.Write(c.data)
		if len(c.data)%2 == 1 {
			out.WriteByte(0)
		}
	}
	bytesOut := out.Bytes()
	binary.LittleEndian.PutUint32(bytesOut[4:8], uint32(len(bytesOut)-8))
	return bytesOut, nil
}

type builtStickerPack struct {
	zipBytes         []byte
	packSize         uint64 // archive length
	fileNames        []string
	trayIconFileName string
}

// buildStickerPackZip packs the stickers and tray icon into the ZIP archive
// a StickerPackMessage carries. Entries are deflated like client-built packs,
// keep sticker order, with the tray icon last. stickerPackSize is the
// archive length, matching client packs.
func buildStickerPackZip(packID string, stickers []packSticker, trayPNG []byte) (*builtStickerPack, error) {
	if len(stickers) == 0 {
		return nil, pkgError.ValidationError("sticker pack must contain at least one sticker")
	}
	built := &builtStickerPack{trayIconFileName: packID + ".png"}
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	modified := time.Now()
	writeEntry := func(name string, data []byte) error {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: modified}
		writer, err := archive.CreateHeader(header)
		if err != nil {
			return err
		}
		if _, err := writer.Write(data); err != nil {
			return err
		}
		return nil
	}
	for i, sticker := range stickers {
		name := stickerPackFileName(sticker.webp)
		if err := writeEntry(name, sticker.webp); err != nil {
			return nil, pkgError.InternalServerError(fmt.Sprintf("failed to pack sticker %d: %v", i+1, err))
		}
		built.fileNames = append(built.fileNames, name)
	}
	if err := writeEntry(built.trayIconFileName, trayPNG); err != nil {
		return nil, pkgError.InternalServerError(fmt.Sprintf("failed to pack tray icon: %v", err))
	}
	if err := archive.Close(); err != nil {
		return nil, pkgError.InternalServerError(fmt.Sprintf("failed to finish sticker pack archive: %v", err))
	}
	built.zipBytes = buf.Bytes()
	built.packSize = uint64(len(built.zipBytes))
	return built, nil
}

// stickerPackTrayPNG renders the 96x96 PNG tray icon WhatsApp shows for the
// pack in the sticker tray.
func stickerPackTrayPNG(cover image.Image) ([]byte, error) {
	squared := padImageSquare(utils.FitBox(cover, stickerPackTraySize, stickerPackTraySize), stickerPackTraySize)
	var buf bytes.Buffer
	if err := png.Encode(&buf, squared); err != nil {
		return nil, pkgError.InternalServerError(fmt.Sprintf("failed to encode tray icon: %v", err))
	}
	return buf.Bytes(), nil
}

// stickerPackThumbnailJPEG renders the 252x252 JPEG preview shown on the
// pack message before the archive downloads. Transparency is flattened onto
// white, matching how the preview card presents the cover.
func stickerPackThumbnailJPEG(cover image.Image) ([]byte, error) {
	squared := padImageSquare(utils.FitBox(cover, stickerPackThumbnailSize, stickerPackThumbnailSize), stickerPackThumbnailSize)
	flattened := imaging.PasteCenter(imaging.New(stickerPackThumbnailSize, stickerPackThumbnailSize, color.White), squared)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, flattened, &jpeg.Options{Quality: 80}); err != nil {
		return nil, pkgError.InternalServerError(fmt.Sprintf("failed to encode sticker pack thumbnail: %v", err))
	}
	return buf.Bytes(), nil
}

func (service serviceSend) SendStickerPack(ctx context.Context, request domainSend.StickerPackRequest) (response domainSend.GenericResponse, err error) {
	err = validations.ValidateSendStickerPack(ctx, request)
	if err != nil {
		return response, err
	}

	client := whatsapp.ClientFromContext(ctx)
	if client == nil {
		return response, pkgError.ErrWaCLI
	}

	dataWaRecipient, err := service.recipientJID(client, request.Phone)
	if err != nil {
		return response, err
	}

	base, err := filepath.Abs(config.PathSendItems)
	if err != nil {
		return response, pkgError.InternalServerError(fmt.Sprintf("failed to resolve sticker pack directory: %v", err))
	}
	dir, err := os.MkdirTemp(base, "stickerpack_")
	if err != nil {
		return response, pkgError.InternalServerError(fmt.Sprintf("failed to create sticker pack directory: %v", err))
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			logrus.Warnf("Failed to clean up sticker pack directory: %v", err)
		}
	}()

	type stickerSource struct {
		file *multipart.FileHeader
		url  string
	}
	sources := make([]stickerSource, 0, request.StickerCount())
	for _, file := range request.Stickers {
		sources = append(sources, stickerSource{file: file})
	}
	for _, stickerURL := range request.StickerURLs {
		sources = append(sources, stickerSource{url: stickerURL})
	}

	packID := strings.TrimSpace(request.PackID)
	if packID == "" {
		packID = uuid.NewString()
	}
	name := strings.TrimSpace(request.Name)
	if name == "" {
		name = defaultStickerPackName
	}
	// Every pack member carries the pack's EXIF metadata; clients register
	// the stickers under this pack ID and reject packs without it.
	exif, err := buildStickerEXIF(packID, name, request.Publisher)
	if err != nil {
		return response, err
	}

	stickers := make([]packSticker, 0, len(sources))
	for i, source := range sources {
		sub := filepath.Join(dir, fmt.Sprintf("sticker-%02d", i))
		if err := os.MkdirAll(sub, 0700); err != nil {
			return response, pkgError.InternalServerError(fmt.Sprintf("failed to create sticker directory: %v", err))
		}
		inputPath := filepath.Join(sub, "input")
		if err := saveStickerSource(ctx, source.file, source.url, inputPath); err != nil {
			return response, err
		}
		webp, animated, _, _, err := convertStickerInput(ctx, sub, inputPath, true)
		if err != nil {
			if _, ok := err.(pkgError.ValidationError); ok {
				return response, pkgError.ValidationError(fmt.Sprintf("sticker %d: %s", i+1, err.Error()))
			}
			return response, err
		}
		webp, err = injectWebPEXIF(webp, exif)
		if err != nil {
			return response, err
		}
		emojis := []string{defaultStickerEmoji}
		if i < len(request.Emojis) && len(request.Emojis[i]) > 0 {
			emojis = request.Emojis[i]
		}
		label := ""
		if i < len(request.AccessibilityLabels) {
			label = request.AccessibilityLabels[i]
		}
		stickers = append(stickers, packSticker{webp: webp, animated: animated, emojis: emojis, accessibilityLabel: label})
	}

	coverImage, err := stickerPackCoverImage(ctx, dir, request)
	if err != nil {
		return response, err
	}
	trayPNG, err := stickerPackTrayPNG(coverImage)
	if err != nil {
		return response, err
	}
	thumbnailJPEG, err := stickerPackThumbnailJPEG(coverImage)
	if err != nil {
		logrus.Warnf("Sticker pack thumbnail generation failed, sending pack without thumbnail: %v", err)
		thumbnailJPEG = nil
	}

	built, err := buildStickerPackZip(packID, stickers, trayPNG)
	if err != nil {
		return response, err
	}
	if int64(len(built.zipBytes)) > config.WhatsappSettingMaxFileSize {
		return response, pkgError.ValidationError(fmt.Sprintf("sticker pack archive exceeds the configured file size limit (%d bytes)", len(built.zipBytes)))
	}

	uploaded, err := service.uploadMedia(ctx, client, whatsmeow.MediaStickerPack, built.zipBytes, dataWaRecipient)
	if err != nil {
		return response, pkgError.WaUploadMediaError(fmt.Sprintf("failed to upload sticker pack: %v", err))
	}

	packMsg := &waE2E.StickerPackMessage{
		StickerPackID:     proto.String(packID),
		Name:              proto.String(name),
		Publisher:         proto.String(request.Publisher),
		FileLength:        proto.Uint64(uploaded.FileLength),
		FileSHA256:        uploaded.FileSHA256,
		FileEncSHA256:     uploaded.FileEncSHA256,
		MediaKey:          uploaded.MediaKey,
		DirectPath:        proto.String(uploaded.DirectPath),
		PackDescription:   proto.String(request.Description),
		MediaKeyTimestamp: proto.Int64(time.Now().Unix()),
		TrayIconFileName:  proto.String(built.trayIconFileName),
		StickerPackSize:   proto.Uint64(built.packSize),
		StickerPackOrigin: waE2E.StickerPackMessage_USER_CREATED.Enum(),
	}
	if request.Caption != "" {
		packMsg.Caption = proto.String(request.Caption)
	}
	for i, sticker := range stickers {
		packMsg.Stickers = append(packMsg.Stickers, &waE2E.StickerPackMessage_Sticker{
			FileName:           proto.String(built.fileNames[i]),
			IsAnimated:         proto.Bool(sticker.animated),
			Emojis:             sticker.emojis,
			AccessibilityLabel: proto.String(sticker.accessibilityLabel),
			IsLottie:           proto.Bool(false),
			Mimetype:           proto.String("image/webp"),
		})
	}

	if thumbnailJPEG != nil {
		service.attachStickerPackThumbnail(ctx, client, packMsg, thumbnailJPEG, uploaded.MediaKey, dataWaRecipient)
	}

	if request.BaseRequest.IsForwarded {
		packMsg.ContextInfo = &waE2E.ContextInfo{
			IsForwarded:     proto.Bool(true),
			ForwardingScore: proto.Uint32(100),
		}
	}
	if request.BaseRequest.Duration != nil && *request.BaseRequest.Duration > 0 {
		if packMsg.ContextInfo == nil {
			packMsg.ContextInfo = &waE2E.ContextInfo{}
		}
		packMsg.ContextInfo.Expiration = proto.Uint32(uint32(*request.BaseRequest.Duration))
	}
	packMsg.ContextInfo = service.mergeReplyContext(ctx, packMsg.ContextInfo, request.ReplyMessageID, dataWaRecipient)
	if packMsg.ContextInfo == nil {
		// Real client packs always carry a contextInfo (empty mention lists);
		// match that shape.
		packMsg.ContextInfo = &waE2E.ContextInfo{}
	}

	msg := &waE2E.Message{StickerPackMessage: packMsg}
	content := fmt.Sprintf("🎨 Sticker Pack: %s", name)
	ts, err := service.wrapSendMessage(ctx, client, dataWaRecipient, msg, content, whatsmeow.SendRequestExtra{MediaHandle: uploaded.Handle})
	if err != nil {
		return response, err
	}

	response.MessageID = ts.ID
	response.Status = fmt.Sprintf("Sticker pack sent to %s (server timestamp: %s)", request.Phone, ts.Timestamp.String())
	response.StickerPackID = packID
	response.StickerCount = len(stickers)
	return response, nil
}

// attachStickerPackThumbnail uploads the pack thumbnail and fills the
// thumbnail fields. Real client packs always carry a thumbnail; without one
// WhatsApp clients show blank sticker tiles and refuse to add the pack. On
// upload failure the pack keeps sending without thumbnail fields.
func (service serviceSend) attachStickerPackThumbnail(ctx context.Context, client *whatsmeow.Client, packMsg *waE2E.StickerPackMessage, thumbnailJPEG, mediaKey []byte, recipient types.JID) {
	if len(mediaKey) == 0 && recipient.Server != types.NewsletterServer {
		logrus.Warn("Sticker pack thumbnail needs the pack media key; sending pack without thumbnail")
		return
	}
	upload := service.uploadStickerPackThumbnailFn
	if upload == nil {
		if client == nil {
			logrus.Warn("Sticker pack thumbnail upload needs a WhatsApp client; sending pack without thumbnail")
			return
		}
		upload = uploadStickerPackThumbnailDefault
	}
	uploaded, err := upload(ctx, client, thumbnailJPEG, mediaKey, recipient)
	if err != nil {
		logrus.Warnf("Sticker pack thumbnail upload failed, sending pack without thumbnail: %v", err)
		return
	}
	sum := sha256.Sum256(thumbnailJPEG)
	packMsg.ThumbnailDirectPath = proto.String(uploaded.DirectPath)
	packMsg.ThumbnailSHA256 = uploaded.FileSHA256
	if len(uploaded.FileEncSHA256) > 0 {
		packMsg.ThumbnailEncSHA256 = uploaded.FileEncSHA256
	}
	packMsg.ThumbnailWidth = proto.Uint32(stickerPackThumbnailSize)
	packMsg.ThumbnailHeight = proto.Uint32(stickerPackThumbnailSize)
	// Client packs carry imageDataHash as base64 of the hex SHA-256.
	packMsg.ImageDataHash = proto.String(base64.StdEncoding.EncodeToString([]byte(hex.EncodeToString(sum[:]))))
}

// stickerPackCoverImage decodes the pack cover still image: the explicit
// cover source when provided, otherwise the first sticker's source.
func stickerPackCoverImage(ctx context.Context, dir string, request domainSend.StickerPackRequest) (image.Image, error) {
	coverURL := ""
	if request.CoverURL != nil {
		coverURL = *request.CoverURL
	}
	if request.Cover == nil && coverURL == "" {
		return decodeStickerStillImage(ctx, filepath.Join(dir, "sticker-00"), filepath.Join(dir, "sticker-00", "input"))
	}
	coverDir := filepath.Join(dir, "cover")
	if err := os.MkdirAll(coverDir, 0700); err != nil {
		return nil, pkgError.InternalServerError(fmt.Sprintf("failed to create cover directory: %v", err))
	}
	coverPath := filepath.Join(coverDir, "input")
	if err := saveStickerSource(ctx, request.Cover, coverURL, coverPath); err != nil {
		return nil, err
	}
	return decodeStickerStillImage(ctx, coverDir, coverPath)
}
