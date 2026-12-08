package validations

import (
	"context"
	"mime/multipart"
	"testing"

	domainSend "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/send"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stickerPackFile(contentType string) *multipart.FileHeader {
	return &multipart.FileHeader{
		Filename: "sticker.png",
		Size:     100,
		Header:   map[string][]string{"Content-Type": {contentType}},
	}
}

func TestValidateSendStickerPack(t *testing.T) {
	base := domainSend.BaseRequest{Phone: "+6289123456"}
	tests := []struct {
		name    string
		request domainSend.StickerPackRequest
		errText string
	}{
		{
			name: "should success with sticker files",
			request: domainSend.StickerPackRequest{
				BaseRequest: base, Name: "Cats", Publisher: "Me",
				Stickers: []*multipart.FileHeader{stickerPackFile("image/png"), stickerPackFile("image/gif")},
				Emojis:   [][]string{{"🐱"}, {"😹", "🔥"}},
			},
		},
		{
			name: "should success with sticker URLs and cover URL",
			request: domainSend.StickerPackRequest{
				BaseRequest: base,
				StickerURLs: []string{"https://example.com/a.png", "https://example.com/b.webp"},
				CoverURL:    func() *string { s := "https://example.com/cover.png"; return &s }(),
			},
		},
		{
			name: "should success mixing files and URLs",
			request: domainSend.StickerPackRequest{
				BaseRequest: base,
				Stickers:    []*multipart.FileHeader{stickerPackFile("image/webp")},
				StickerURLs: []string{"https://example.com/b.png"},
				Cover:       stickerPackFile("image/jpeg"),
				PackID:      "my pack v1",
			},
		},
		{
			name:    "should error without stickers",
			request: domainSend.StickerPackRequest{BaseRequest: base},
			errText: "at least one sticker",
		},
		{
			name: "should error with too many stickers",
			request: func() domainSend.StickerPackRequest {
				req := domainSend.StickerPackRequest{BaseRequest: base}
				for range maxStickerPackStickers + 1 {
					req.StickerURLs = append(req.StickerURLs, "https://example.com/a.png")
				}
				return req
			}(),
			errText: "maximum limit of 60 stickers",
		},
		{
			name: "should error with unsupported sticker type",
			request: domainSend.StickerPackRequest{
				BaseRequest: base,
				Stickers:    []*multipart.FileHeader{stickerPackFile("image/png"), stickerPackFile("image/bmp")},
			},
			errText: "sticker 2: your sticker is not allowed",
		},
		{
			name: "should error with invalid sticker URL",
			request: domainSend.StickerPackRequest{
				BaseRequest: base,
				StickerURLs: []string{"not-a-valid-url"},
			},
			errText: "sticker_urls 1: must be a valid URL",
		},
		{
			name: "should error with both cover file and cover URL",
			request: domainSend.StickerPackRequest{
				BaseRequest: base,
				Stickers:    []*multipart.FileHeader{stickerPackFile("image/png")},
				Cover:       stickerPackFile("image/png"),
				CoverURL:    func() *string { s := "https://example.com/cover.png"; return &s }(),
			},
			errText: "cannot provide both Cover file and CoverURL",
		},
		{
			name: "should error with too many emojis",
			request: domainSend.StickerPackRequest{
				BaseRequest: base,
				Stickers:    []*multipart.FileHeader{stickerPackFile("image/png")},
				Emojis:      [][]string{{"😀", "😁", "😂", "🤣"}},
			},
			errText: "at most 3 emojis per sticker",
		},
		{
			name: "should error with more emoji entries than stickers",
			request: domainSend.StickerPackRequest{
				BaseRequest: base,
				Stickers:    []*multipart.FileHeader{stickerPackFile("image/png")},
				Emojis:      [][]string{{"😀"}, {"😁"}},
			},
			errText: "emojis must not have more entries than stickers",
		},
		{
			name: "should error with path separator in pack_id",
			request: domainSend.StickerPackRequest{
				BaseRequest: base,
				Stickers:    []*multipart.FileHeader{stickerPackFile("image/png")},
				PackID:      "a/b",
			},
			errText: "pack_id must not contain path separators",
		},
		{
			name: "should error with invalid duration",
			request: domainSend.StickerPackRequest{
				BaseRequest: domainSend.BaseRequest{Phone: "+6289123456", Duration: func() *int { d := -1; return &d }()},
				Stickers:    []*multipart.FileHeader{stickerPackFile("image/png")},
			},
			errText: "duration must be one of",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSendStickerPack(context.Background(), tt.request)
			if tt.errText == "" {
				assert.NoError(t, err)
			} else {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errText)
			}
		})
	}
}
