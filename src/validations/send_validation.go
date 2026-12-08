package validations

import (
	"context"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	domainSend "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/send"
	pkgError "github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/error"
	"github.com/dustin/go-humanize"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"go.mau.fi/whatsmeow/types"
)

// ValidDurationValues contains WhatsApp's allowed disappearing message durations in seconds.
// 0 = no expiry/disabled, 86400 = 24 hours, 604800 = 7 days, 7776000 = 90 days.
var ValidDurationValues = []int{
	0,       // No expiry / disabled
	86400,   // 24 hours
	604800,  // 7 days
	7776000, // 90 days
}

// validateDuration validates that the duration pointer is nil or one of WhatsApp's standard values.
func validateDuration(dur *int) error {
	if dur == nil {
		return nil
	}
	for _, valid := range ValidDurationValues {
		if *dur == valid {
			return nil
		}
	}
	return pkgError.ValidationError(
		"duration must be one of: 0 (no expiry), 86400 (24h), 604800 (7d), 7776000 (90d)",
	)
}

// validateAllowReshare rejects allow_reshare outside a status post: the
// reshare eligibility flag only has meaning on status@broadcast.
func validateAllowReshare(allow bool, phone string) error {
	if allow && strings.TrimSpace(phone) != types.StatusBroadcastJID.String() {
		return pkgError.ValidationError("allow_reshare is only supported when phone is status@broadcast")
	}
	return nil
}

// validatePhoneNumber validates that the phone number is in international format (not starting with 0)
func validatePhoneNumber(phone string) error {
	phoneNumber := strings.TrimSpace(phone)
	if phoneNumber == "" {
		return pkgError.ValidationError("phone number cannot be empty")
	}

	// Remove + prefix if present for validation
	if len(phoneNumber) > 0 && phoneNumber[0] == '+' {
		phoneNumber = phoneNumber[1:]
	}
	if phoneNumber == "" {
		return pkgError.ValidationError("phone number cannot be empty")
	}

	// Check if phone number starts with 0 (indicating local format)
	if len(phoneNumber) > 0 && phoneNumber[0] == '0' {
		return pkgError.ValidationError("phone number must be in international format (should not start with 0). For Indonesian numbers, use 62xxx format instead of 08xxx")
	}

	return nil
}

func ValidateSendMessage(ctx context.Context, request domainSend.MessageRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
		validation.Field(&request.Message, validation.Required),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	// Custom validation for optional Duration
	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	if err := validateAllowReshare(request.AllowReshare, request.Phone); err != nil {
		return err
	}

	return validateMentions(request.Mentions)
}

// validateMentions checks explicit (ghost) mentions; "@everyone" is a keyword, not a phone.
func validateMentions(mentions []string) error {
	for _, mention := range mentions {
		if mention == "@everyone" {
			continue
		}
		if err := validatePhoneNumber(mention); err != nil {
			return pkgError.ValidationError(fmt.Sprintf("mention %s: phone number must be in international format", mention))
		}
	}
	return nil
}

func ValidateSendImage(ctx context.Context, request domainSend.ImageRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	if request.Image == nil && (request.ImageURL == nil || *request.ImageURL == "") {
		return pkgError.ValidationError("either Image or ImageURL must be provided")
	}

	if request.Image != nil {
		availableMimes := map[string]bool{
			"image/jpeg": true,
			"image/jpg":  true,
			"image/png":  true,
		}

		if !availableMimes[request.Image.Header.Get("Content-Type")] {
			return pkgError.ValidationError("your image is not allowed. please use jpg/jpeg/png")
		}
	}

	if request.ImageURL != nil {
		if *request.ImageURL == "" {
			return pkgError.ValidationError("ImageURL cannot be empty")
		}

		err := validation.Validate(*request.ImageURL, is.URL)
		if err != nil {
			return pkgError.ValidationError("ImageURL must be a valid URL")
		}
	}

	// Validate duration
	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	if err := validateAllowReshare(request.AllowReshare, request.Phone); err != nil {
		return err
	}

	return validateMentions(request.Mentions)
}

func ValidateSendSticker(ctx context.Context, request domainSend.StickerRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	// Either Sticker or StickerURL must be provided
	if request.Sticker == nil && (request.StickerURL == nil || *request.StickerURL == "") {
		return pkgError.ValidationError("either Sticker or StickerURL must be provided")
	}

	// Both cannot be provided at the same time
	if request.Sticker != nil && request.StickerURL != nil && *request.StickerURL != "" {
		return pkgError.ValidationError("cannot provide both Sticker file and StickerURL")
	}

	// Validate file type if sticker file is provided
	if request.Sticker != nil {
		if err := validateStickerUpload(request.Sticker); err != nil {
			return err
		}
	}

	// Validate URL if provided
	if request.StickerURL != nil && *request.StickerURL != "" {
		err := validation.Validate(*request.StickerURL, is.URL)
		if err != nil {
			return pkgError.ValidationError("StickerURL must be a valid URL")
		}
	}

	// Validate duration
	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	return nil
}

// validateStickerUpload checks one sticker image upload: an allowed image
// MIME type, plus the configured size limit for GIF sources (the animated
// conversion reads the whole GIF, so oversized GIFs are rejected up front
// even when the upload is mislabeled).
func validateStickerUpload(file *multipart.FileHeader) error {
	availableMimes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/webp": true, // Also accept WebP directly
		"image/gif":  true, // Support GIF for animated stickers
	}

	if !availableMimes[file.Header.Get("Content-Type")] {
		return pkgError.ValidationError("your sticker is not allowed. please use jpg/jpeg/png/webp/gif")
	}
	if file.Size > config.WhatsappSettingMaxImageSize {
		// Inspect the signature before staging even if the upload is mislabeled.
		opened, err := file.Open()
		if err != nil {
			return pkgError.InternalServerError(fmt.Sprintf("failed to open sticker upload: %v", err))
		}
		defer opened.Close()
		var header [6]byte
		n, err := io.ReadFull(opened, header[:])
		if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
			return pkgError.InternalServerError(fmt.Sprintf("failed to read sticker header: %v", err))
		}
		if file.Header.Get("Content-Type") == "image/gif" || http.DetectContentType(header[:n]) == "image/gif" {
			return pkgError.ValidationError("GIF exceeds the configured image size limit")
		}
	}
	return nil
}

// Sticker pack limits enforced by the API. The sticker count cap matches the
// StickerPackMessage packs WhatsApp clients accept in chat; the text caps are
// API guardrails, not protocol constants.
const (
	maxStickerPackStickers   = 60
	maxStickerPackNameRunes  = 128
	maxStickerPackTextRunes  = 512
	maxStickerPackCaptionLen = 1024
	maxStickerPackIDRunes    = 128
	maxStickerEmojis         = 3
	maxStickerEmojiRunes     = 16
	maxStickerLabelRunes     = 128
)

func ValidateSendStickerPack(ctx context.Context, request domainSend.StickerPackRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
	)
	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	count := request.StickerCount()
	if count == 0 {
		return pkgError.ValidationError("sticker pack must contain at least one sticker (stickers files or sticker_urls)")
	}
	if count > maxStickerPackStickers {
		return pkgError.ValidationError(fmt.Sprintf("sticker pack exceeds the maximum limit of %d stickers", maxStickerPackStickers))
	}

	if utf8.RuneCountInString(request.Name) > maxStickerPackNameRunes {
		return pkgError.ValidationError(fmt.Sprintf("name must be at most %d characters", maxStickerPackNameRunes))
	}
	if utf8.RuneCountInString(request.Publisher) > maxStickerPackNameRunes {
		return pkgError.ValidationError(fmt.Sprintf("publisher must be at most %d characters", maxStickerPackNameRunes))
	}
	if utf8.RuneCountInString(request.Description) > maxStickerPackTextRunes {
		return pkgError.ValidationError(fmt.Sprintf("description must be at most %d characters", maxStickerPackTextRunes))
	}
	if utf8.RuneCountInString(request.Caption) > maxStickerPackCaptionLen {
		return pkgError.ValidationError(fmt.Sprintf("caption must be at most %d characters", maxStickerPackCaptionLen))
	}
	if err := validateStickerPackID(request.PackID); err != nil {
		return err
	}

	for i, sticker := range request.Stickers {
		if sticker == nil {
			return pkgError.ValidationError(fmt.Sprintf("sticker %d: file is missing", i+1))
		}
		if err := validateStickerUpload(sticker); err != nil {
			if _, ok := err.(pkgError.ValidationError); ok {
				return pkgError.ValidationError(fmt.Sprintf("sticker %d: %s", i+1, err.Error()))
			}
			return err
		}
	}
	for i, stickerURL := range request.StickerURLs {
		if strings.TrimSpace(stickerURL) == "" {
			return pkgError.ValidationError(fmt.Sprintf("sticker_urls %d: URL cannot be empty", i+1))
		}
		if err := validation.Validate(stickerURL, is.URL); err != nil {
			return pkgError.ValidationError(fmt.Sprintf("sticker_urls %d: must be a valid URL", i+1))
		}
	}

	if request.Cover != nil && request.CoverURL != nil && *request.CoverURL != "" {
		return pkgError.ValidationError("cannot provide both Cover file and CoverURL")
	}
	if request.Cover != nil {
		if err := validateStickerUpload(request.Cover); err != nil {
			if _, ok := err.(pkgError.ValidationError); ok {
				return pkgError.ValidationError(fmt.Sprintf("cover: %s", err.Error()))
			}
			return err
		}
	}
	if request.CoverURL != nil && *request.CoverURL != "" {
		if err := validation.Validate(*request.CoverURL, is.URL); err != nil {
			return pkgError.ValidationError("CoverURL must be a valid URL")
		}
	}

	if len(request.Emojis) > count {
		return pkgError.ValidationError("emojis must not have more entries than stickers")
	}
	for i, emojis := range request.Emojis {
		if len(emojis) > maxStickerEmojis {
			return pkgError.ValidationError(fmt.Sprintf("sticker %d: at most %d emojis per sticker", i+1, maxStickerEmojis))
		}
		for _, emoji := range emojis {
			if strings.TrimSpace(emoji) == "" || utf8.RuneCountInString(emoji) > maxStickerEmojiRunes {
				return pkgError.ValidationError(fmt.Sprintf("sticker %d: each emoji must be 1-%d characters", i+1, maxStickerEmojiRunes))
			}
		}
	}
	if len(request.AccessibilityLabels) > count {
		return pkgError.ValidationError("accessibility_labels must not have more entries than stickers")
	}
	for i, label := range request.AccessibilityLabels {
		if utf8.RuneCountInString(label) > maxStickerLabelRunes {
			return pkgError.ValidationError(fmt.Sprintf("sticker %d: accessibility label must be at most %d characters", i+1, maxStickerLabelRunes))
		}
	}

	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	return nil
}

// validateStickerPackID guards the optional caller-chosen pack ID. The ID
// becomes part of the tray icon file name inside the pack archive, so path
// separators and control characters are rejected.
func validateStickerPackID(packID string) error {
	if packID == "" {
		return nil
	}
	if utf8.RuneCountInString(packID) > maxStickerPackIDRunes {
		return pkgError.ValidationError(fmt.Sprintf("pack_id must be at most %d characters", maxStickerPackIDRunes))
	}
	for _, r := range packID {
		if r == '/' || r == '\\' || r < 0x20 || r == 0x7f {
			return pkgError.ValidationError("pack_id must not contain path separators or control characters")
		}
	}
	if strings.TrimSpace(packID) != packID || packID == "." || packID == ".." {
		return pkgError.ValidationError("pack_id must not have leading or trailing spaces")
	}
	return nil
}

func ValidateSendFile(ctx context.Context, request domainSend.FileRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	// Either File or FileURL must be provided
	if request.File == nil && (request.FileURL == nil || *request.FileURL == "") {
		return pkgError.ValidationError("either File or FileURL must be provided")
	}

	if request.File != nil {
		if request.File.Size > config.WhatsappSettingMaxFileSize { // 10MB
			maxSizeString := humanize.Bytes(uint64(config.WhatsappSettingMaxFileSize))
			return pkgError.ValidationError(fmt.Sprintf("max file upload is %s, please upload in cloud and send via text if your file is higher than %s", maxSizeString, maxSizeString))
		}
	}

	if request.FileURL != nil {
		if *request.FileURL == "" {
			return pkgError.ValidationError("FileURL cannot be empty")
		}
		if err := validation.Validate(*request.FileURL, is.URL); err != nil {
			return pkgError.ValidationError("FileURL must be a valid URL")
		}
	}

	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	return validateMentions(request.Mentions)
}

func ValidateSendVideo(ctx context.Context, request domainSend.VideoRequest) error {
	// Validate common required fields
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	// Ensure at least one of Video or VideoURL is provided
	if request.Video == nil && (request.VideoURL == nil || *request.VideoURL == "") {
		return pkgError.ValidationError("either Video or VideoURL must be provided")
	}

	// If Video file provided perform MIME / size validation
	if request.Video != nil {
		availableMimes := map[string]bool{
			"video/mp4":        true,
			"video/x-matroska": true,
			"video/avi":        true,
			"video/x-msvideo":  true,
		}

		if !availableMimes[request.Video.Header.Get("Content-Type")] {
			return pkgError.ValidationError("your video type is not allowed. please use mp4/mkv/avi/x-msvideo")
		}

		if request.Video.Size > config.WhatsappSettingMaxVideoSize { // 30MB
			maxSizeString := humanize.Bytes(uint64(config.WhatsappSettingMaxVideoSize))
			return pkgError.ValidationError(fmt.Sprintf("max video upload is %s, please upload in cloud and send via text if your file is higher than %s", maxSizeString, maxSizeString))
		}
	}

	// If VideoURL provided, validate url
	if request.VideoURL != nil {
		if *request.VideoURL == "" {
			return pkgError.ValidationError("VideoURL cannot be empty")
		}

		if err := validation.Validate(*request.VideoURL, is.URL); err != nil {
			return pkgError.ValidationError("VideoURL must be a valid URL")
		}
	}

	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	if err := validateAllowReshare(request.AllowReshare, request.Phone); err != nil {
		return err
	}

	return validateMentions(request.Mentions)
}

func ValidateSendContact(ctx context.Context, request domainSend.ContactRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
		validation.Field(&request.ContactPhone, validation.Required),
		validation.Field(&request.ContactName, validation.Required),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	// Custom validation for contact phone number format
	if err := validatePhoneNumber(request.ContactPhone); err != nil {
		return pkgError.ValidationError("contact " + err.Error())
	}

	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	return nil
}

func ValidateSendLink(ctx context.Context, request domainSend.LinkRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
		validation.Field(&request.Link, validation.Required, is.URL),
		validation.Field(&request.Caption, validation.Required),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	return nil
}

func ValidateSendLocation(ctx context.Context, request domainSend.LocationRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
		validation.Field(&request.Latitude, validation.Required, is.Latitude),
		validation.Field(&request.Longitude, validation.Required, is.Longitude),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	return nil
}

func ValidateSendAudio(ctx context.Context, request domainSend.AudioRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	// Ensure at least one of Audio or AudioURL is provided
	if request.Audio == nil && (request.AudioURL == nil || *request.AudioURL == "") {
		return pkgError.ValidationError("either Audio or AudioURL must be provided")
	}

	// If Audio file is provided, validate file MIME
	if request.Audio != nil {
		availableMimes := map[string]bool{
			"audio/aac":      true,
			"audio/amr":      true,
			"audio/flac":     true,
			"audio/m4a":      true,
			"audio/m4r":      true,
			"audio/mp3":      true,
			"audio/mp4":      true,
			"audio/mpeg":     true,
			"audio/ogg":      true,
			"audio/wma":      true,
			"audio/x-ms-wma": true,
			"audio/wav":      true,
			"audio/vnd.wav":  true,
			"audio/vnd.wave": true,
			"audio/wave":     true,
			"audio/x-pn-wav": true,
			"audio/x-wav":    true,
		}
		availableMimesStr := ""

		// Sort MIME types for consistent error message order
		mimeKeys := make([]string, 0, len(availableMimes))
		for k := range availableMimes {
			mimeKeys = append(mimeKeys, k)
		}
		sort.Strings(mimeKeys)

		for _, k := range mimeKeys {
			availableMimesStr += k + ","
		}

		if !availableMimes[request.Audio.Header.Get("Content-Type")] {
			return pkgError.ValidationError(fmt.Sprintf("your audio type is not allowed. please use (%s)", availableMimesStr))
		}
	}

	// If AudioURL provided, basic URL validation
	if request.AudioURL != nil {
		if *request.AudioURL == "" {
			return pkgError.ValidationError("AudioURL cannot be empty")
		}

		if err := validation.Validate(*request.AudioURL, is.URL); err != nil {
			return pkgError.ValidationError("AudioURL must be a valid URL")
		}
	}

	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	return nil
}

func ValidateSendPoll(ctx context.Context, request domainSend.PollRequest) error {
	// Validate options first to ensure it is not blank before validating MaxAnswer
	if len(request.Options) == 0 {
		return pkgError.ValidationError("options: cannot be blank.")
	}
	if request.MaxAnswer > 0 && uint64(request.MaxAnswer) > uint64(math.MaxUint32) {
		return pkgError.ValidationError(fmt.Sprintf("max_answer: must be no greater than %d.", uint64(math.MaxUint32)))
	}

	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
		validation.Field(&request.Question, validation.Required),

		validation.Field(&request.Options, validation.Each(validation.Required)),

		validation.Field(&request.MaxAnswer, validation.Required),
		validation.Field(&request.MaxAnswer, validation.Min(1)),
		validation.Field(&request.MaxAnswer, validation.Max(len(request.Options))),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	// validate options should be unique each other
	uniqueOptions := make(map[string]bool)
	for _, option := range request.Options {
		if _, ok := uniqueOptions[option]; ok {
			return pkgError.ValidationError("options should be unique")
		}
		uniqueOptions[option] = true
	}

	return nil
}

func ValidateSendPresence(ctx context.Context, request domainSend.PresenceRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Type, validation.In("available", "unavailable")),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	return nil
}

func ValidateSendChatPresence(ctx context.Context, request domainSend.ChatPresenceRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.Phone, validation.Required),
		validation.Field(&request.Action, validation.Required, validation.In("start", "stop")),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	// Custom validation for phone number format
	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	return nil
}

func ValidateForwardMessage(ctx context.Context, request domainSend.ForwardRequest) error {
	err := validation.ValidateStructWithContext(ctx, &request,
		validation.Field(&request.MessageID, validation.Required),
		validation.Field(&request.Phone, validation.Required),
	)

	if err != nil {
		return pkgError.ValidationError(err.Error())
	}

	if err := validatePhoneNumber(request.Phone); err != nil {
		return err
	}

	if err := validateDuration(request.Duration); err != nil {
		return err
	}

	return nil
}
