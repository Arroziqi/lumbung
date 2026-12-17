package app

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/modules/capture/internal/domain/photo"
)

// OCR reads the text of an image (ADR-0035): the ocr-struk client, or the fake in test
// mode. It returns ErrImageUnreadable when the service cannot decode the image and
// ErrOCRUnavailable (wrapped) when it is off, failing or too slow.
type OCR interface {
	Read(ctx context.Context, image []byte, name string) (string, error)
}

var (
	// ErrOCRUnavailable: the OCR service is off, failed or timed out (SRS-PHO-004).
	ErrOCRUnavailable = errors.New("ocr unavailable")
	// ErrImageUnreadable: the OCR service could not decode the image.
	ErrImageUnreadable = errors.New("image unreadable")
)

// ParsePhoto reads a photo and its caption into drafts without saving (SRS-PHO-001..004,
// BR-039). Any member. Neither the image nor the OCR text is stored or logged
// (SRS-PHO-002).
type ParsePhoto struct {
	Entry ParseEntry
	OCR   OCR // nil = photo entry off (no OCR_URL)
}

// PhotoResult is what was read: the kind, the OCR text, the composed parser text ("" for
// nothing to parse) and the drafts.
type PhotoResult struct {
	Kind    photo.Kind
	OCRText string
	Text    string
	Drafts  []parser.Draft
}

// Execute validates the input, reads the image, composes the parser text (BR-039) and
// parses it like ParseEntry.
func (uc ParsePhoto) Execute(ctx context.Context, a actor.Actor, image []byte, name, caption string) (PhotoResult, error) {
	text, err := uc.Read(ctx, image, name, caption)
	if err != nil {
		return PhotoResult{}, err
	}
	today := uc.Entry.today(a)
	r := photo.Compose(photo.Input{OCRText: text, Caption: caption, Today: today})
	out := PhotoResult{Kind: r.Kind, OCRText: text, Text: fitText(r.Text)}
	if out.Text == "" {
		return out, nil
	}
	if out.Drafts, err = uc.Entry.parse(ctx, a, out.Text, today); err != nil {
		return PhotoResult{}, err
	}
	if r.Description != "" {
		for i := range out.Drafts {
			out.Drafts[i].Description = r.Description
		}
	}
	return out, nil
}

// Read validates the input and returns the image's OCR text, held in memory only
// (SRS-PHO-002): a validation error for a bad image or caption (SRS-PHO-001), 503
// ocr_unavailable when OCR is off or failing (SRS-PHO-004). The chat reads photos with it
// too (SRS-PHO-006).
func (uc ParsePhoto) Read(ctx context.Context, image []byte, name, caption string) (string, error) {
	if err := validatePhoto(image, caption); err != nil {
		return "", err
	}
	if uc.OCR == nil {
		return "", apperr.Unavailable("ocr_unavailable", errors.New("OCR_URL not set"))
	}
	text, err := uc.OCR.Read(ctx, image, name)
	switch {
	case errors.Is(err, ErrImageUnreadable):
		return "", apperr.Validation(apperr.FieldError{Field: "image", Code: "unreadable"})
	case err != nil:
		return "", apperr.Unavailable("ocr_unavailable", err)
	}
	return text, nil
}

// validatePhoto checks SRS-PHO-001: an image of a known type within the size limit, a
// caption within its length.
func validatePhoto(image []byte, caption string) error {
	var fields []apperr.FieldError
	switch _, ok := photo.ImageType(image); {
	case len(image) == 0:
		fields = append(fields, apperr.FieldError{Field: "image", Code: "required"})
	case len(image) > photo.MaxImageBytes:
		fields = append(fields, apperr.FieldError{Field: "image", Code: "too_large"})
	case !ok:
		fields = append(fields, apperr.FieldError{Field: "image", Code: "unsupported"})
	}
	if utf8.RuneCountInString(caption) > photo.MaxCaptionLen {
		fields = append(fields, apperr.FieldError{Field: "caption", Code: "too_long"})
	}
	if len(fields) > 0 {
		return apperr.Validation(fields...)
	}
	return nil
}

// fitText keeps the composed text within the parser's limit (SRS-PRS-004) by dropping
// whole lines from the end: a very long receipt loses its last rows, not the request.
func fitText(s string) string {
	if utf8.RuneCountInString(s) <= parser.MaxTextLen {
		return s
	}
	lines := strings.Split(s, "\n")
	for len(lines) > 1 && utf8.RuneCountInString(strings.Join(lines, "\n")) > parser.MaxTextLen {
		lines = lines[:len(lines)-1]
	}
	out := strings.Join(lines, "\n")
	if r := []rune(out); len(r) > parser.MaxTextLen {
		out = string(r[:parser.MaxTextLen])
	}
	return out
}
