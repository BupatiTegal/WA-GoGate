package send

import "mime/multipart"

// StickerPackRequest sends a WhatsApp sticker pack (StickerPackMessage): a set
// of stickers the recipient can add as one pack. Stickers come from uploaded
// files (Stickers) and/or remote images (StickerURLs); files keep their upload
// order first, then URLs in request order. Emojis and AccessibilityLabels are
// indexed by that combined sticker order and may be shorter than the sticker
// list. Cover is the pack tray icon source; when omitted, the first sticker
// is used. PackID may be left empty to generate one.
type StickerPackRequest struct {
	BaseRequest
	ReplyMessageID      *string                 `json:"reply_message_id" form:"reply_message_id"`
	Name                string                  `json:"name" form:"name"`
	Publisher           string                  `json:"publisher" form:"publisher"`
	Description         string                  `json:"description" form:"description"`
	Caption             string                  `json:"caption" form:"caption"`
	PackID              string                  `json:"pack_id,omitempty" form:"pack_id"`
	Stickers            []*multipart.FileHeader `json:"stickers" form:"stickers"`
	StickerURLs         []string                `json:"sticker_urls,omitempty" form:"sticker_urls"`
	Cover               *multipart.FileHeader   `json:"cover" form:"cover"`
	CoverURL            *string                 `json:"cover_url,omitempty" form:"cover_url"`
	Emojis              [][]string              `json:"emojis,omitempty" form:"emojis"`
	AccessibilityLabels []string                `json:"accessibility_labels,omitempty" form:"accessibility_labels"`
}

// StickerCount returns how many stickers the request carries across both
// sources (uploaded files first, then URLs).
func (r StickerPackRequest) StickerCount() int {
	return len(r.Stickers) + len(r.StickerURLs)
}
