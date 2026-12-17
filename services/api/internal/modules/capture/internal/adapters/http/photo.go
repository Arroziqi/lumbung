package http

import (
	"errors"
	"io"
	"net/http"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/modules/capture/internal/domain/photo"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

// photoReadingDTO is PhotoReading.
type photoReadingDTO struct {
	Kind    string     `json:"kind"`
	OCRText string     `json:"ocr_text"`
	Text    *string    `json:"text"`
	Drafts  []draftDTO `json:"drafts"`
}

// parsePhoto is parseEntryPhoto (SRS-PHO-001): multipart image and caption; nothing is
// stored and the image is never logged (SRS-PHO-002).
func (h *Handlers) parsePhoto(w http.ResponseWriter, r *http.Request) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	image, name, caption, err := readPhotoForm(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	res, err := h.ParsePhoto.Execute(r.Context(), a, image, name, caption)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	out := photoReadingDTO{Kind: string(res.Kind), OCRText: res.OCRText, Drafts: make([]draftDTO, 0, len(res.Drafts))}
	if res.Text != "" {
		t := res.Text
		out.Text = &t
	}
	for _, d := range res.Drafts {
		out.Drafts = append(out.Drafts, toDraft(d))
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
}

// readPhotoForm reads the parts "image" and "caption"; the body limit (1 MiB) bounds
// the whole request.
func readPhotoForm(r *http.Request) (image []byte, name, caption string, err error) {
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, "", "", apperr.Validation(apperr.FieldError{Field: "image", Code: "required"})
	}
	for {
		p, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, "", "", bodyError(err)
		}
		switch p.FormName() {
		case "image":
			if image, err = io.ReadAll(io.LimitReader(p, photo.MaxImageBytes+1)); err != nil {
				return nil, "", "", bodyError(err)
			}
			name = p.FileName()
		case "caption":
			b, err := io.ReadAll(io.LimitReader(p, 4*photo.MaxCaptionLen+1))
			if err != nil {
				return nil, "", "", bodyError(err)
			}
			caption = string(b)
		}
		_ = p.Close()
	}
	return image, name, caption, nil
}

func bodyError(err error) error {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return apperr.Validation(apperr.FieldError{Field: "image", Code: "too_large"})
	}
	return apperr.Validation(apperr.FieldError{Field: "image", Code: "unreadable"})
}
