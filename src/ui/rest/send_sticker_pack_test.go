package rest

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	domainSend "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/send"
	"github.com/aldinokemal/go-whatsapp-web-multidevice/ui/rest/middleware"
	"github.com/gofiber/fiber/v3"
)

type stickerPackStubUsecase struct {
	domainSend.ISendUsecase
	received domainSend.StickerPackRequest
	called   bool
}

func (s *stickerPackStubUsecase) SendStickerPack(_ context.Context, request domainSend.StickerPackRequest) (domainSend.GenericResponse, error) {
	s.called = true
	s.received = request
	return domainSend.GenericResponse{Status: "ok", StickerPackID: "pack-1", StickerCount: request.StickerCount()}, nil
}

func newStickerPackTestApp(stub *stickerPackStubUsecase) *fiber.App {
	app := fiber.New()
	app.Use(middleware.Recovery())
	controller := Send{Service: stub}
	app.Post("/send/sticker-pack", controller.SendStickerPack)
	return app
}

func TestSendStickerPackMultipart(t *testing.T) {
	stub := &stickerPackStubUsecase{}
	app := newStickerPackTestApp(stub)

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	fields := map[string]string{
		"phone":       "628123456789",
		"name":        "Cats",
		"publisher":   "Me",
		"description": "Cat stickers",
		"pack_id":     "cats-v1",
		"emojis":      `[["🔥"],["😹","✨"]]`,
	}
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatalf("WriteField %s: %v", key, err)
		}
	}
	if err := writer.WriteField("sticker_urls", "https://example.com/three.png"); err != nil {
		t.Fatalf("WriteField sticker_urls: %v", err)
	}
	for _, name := range []string{"one.png", "two.png"} {
		part, err := writer.CreatePart(textproto.MIMEHeader{
			"Content-Disposition": {`form-data; name="stickers"; filename="` + name + `"`},
			"Content-Type":        {"image/png"},
		})
		if err != nil {
			t.Fatalf("CreatePart: %v", err)
		}
		if _, err := part.Write([]byte("png-bytes")); err != nil {
			t.Fatalf("write part: %v", err)
		}
	}
	cover, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="cover"; filename="cover.png"`},
		"Content-Type":        {"image/png"},
	})
	if err != nil {
		t.Fatalf("CreatePart cover: %v", err)
	}
	if _, err := cover.Write([]byte("cover-bytes")); err != nil {
		t.Fatalf("write cover: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/send/sticker-pack", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if !stub.called {
		t.Fatalf("usecase SendStickerPack was not called")
	}
	got := stub.received
	if got.Phone != "628123456789@s.whatsapp.net" {
		t.Fatalf("Phone = %q, want sanitized JID", got.Phone)
	}
	if got.Name != "Cats" || got.Publisher != "Me" || got.Description != "Cat stickers" || got.PackID != "cats-v1" {
		t.Fatalf("metadata = %+v", got)
	}
	if len(got.Stickers) != 2 || got.Stickers[0].Filename != "one.png" || got.Stickers[1].Filename != "two.png" {
		t.Fatalf("Stickers = %+v, want two files in order", got.Stickers)
	}
	if got.Cover == nil || got.Cover.Filename != "cover.png" {
		t.Fatalf("Cover = %+v, want cover.png", got.Cover)
	}
	if len(got.StickerURLs) != 1 || got.StickerURLs[0] != "https://example.com/three.png" {
		t.Fatalf("StickerURLs = %v", got.StickerURLs)
	}
	if len(got.Emojis) != 2 || got.Emojis[0][0] != "🔥" || got.Emojis[1][1] != "✨" {
		t.Fatalf("Emojis = %v", got.Emojis)
	}
}

func TestSendStickerPackJSON(t *testing.T) {
	stub := &stickerPackStubUsecase{}
	app := newStickerPackTestApp(stub)

	body := `{"phone":"628123456789","name":"Cats","sticker_urls":["https://example.com/a.png","https://example.com/b.png"],"cover_url":"https://example.com/cover.png","emojis":[["🔥"]]}`
	req := httptest.NewRequest(http.MethodPost, "/send/sticker-pack", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if !stub.called {
		t.Fatalf("usecase SendStickerPack was not called")
	}
	got := stub.received
	if len(got.StickerURLs) != 2 {
		t.Fatalf("StickerURLs = %v, want two URLs", got.StickerURLs)
	}
	if got.CoverURL == nil || *got.CoverURL != "https://example.com/cover.png" {
		t.Fatalf("CoverURL = %v", got.CoverURL)
	}
	if len(got.Emojis) != 1 || got.Emojis[0][0] != "🔥" {
		t.Fatalf("Emojis = %v", got.Emojis)
	}
}
