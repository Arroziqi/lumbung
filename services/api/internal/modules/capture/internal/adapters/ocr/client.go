// Package ocr is the client of the self-hosted OCR service ocr-struk (ADR-0035):
// POST {base}/api/v1/ocr with the image as the multipart part "file"; the answer's
// "text" is the read text. Images and text are never logged (SRS-PHO-002).
package ocr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path"
	"strings"
	"time"

	"lumbung/services/api/internal/modules/capture/internal/app"
	"lumbung/services/api/internal/modules/capture/internal/domain/photo"
)

// Timeout bounds one OCR call (SRS-PHO-004), below the API's request timeout.
const Timeout = 10 * time.Second

// maxAnswer caps the answer read from the service.
const maxAnswer = 1 << 20

// Client calls ocr-struk.
type Client struct {
	base string
	http *http.Client
}

// New returns a client for the service at base (OCR_URL, e.g. http://127.0.0.1:8001).
func New(base string) *Client {
	return &Client{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: Timeout}}
}

// Read sends the image and returns the text. A 400 or 422 answer (unsupported or
// undecodable image) is app.ErrImageUnreadable; anything else that is not a 200 with
// JSON, a network error or a timeout wraps app.ErrOCRUnavailable.
func (c *Client) Read(ctx context.Context, image []byte, name string) (string, error) {
	body, contentType, err := form(image, name)
	if err != nil {
		return "", fmt.Errorf("%w: %v", app.ErrOCRUnavailable, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/v1/ocr", body)
	if err != nil {
		return "", fmt.Errorf("%w: %v", app.ErrOCRUnavailable, err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", app.ErrOCRUnavailable, err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return "", app.ErrImageUnreadable
	default:
		return "", fmt.Errorf("%w: status %d", app.ErrOCRUnavailable, res.StatusCode)
	}
	var out struct {
		Text *string `json:"text"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxAnswer)).Decode(&out); err != nil || out.Text == nil {
		return "", fmt.Errorf("%w: bad answer", app.ErrOCRUnavailable)
	}
	return *out.Text, nil
}

// form builds the multipart body with the image's own media type; the file name keeps
// only its base name and gets the extension the service expects.
func form(image []byte, name string) (io.Reader, string, error) {
	mediaType, _ := photo.ImageType(image)
	ext := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}[mediaType]
	base := strings.TrimSuffix(path.Base(strings.ReplaceAll(name, "\\", "/")), path.Ext(name))
	if base == "" || base == "." || base == "/" {
		base = "photo"
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, base+ext))
	h.Set("Content-Type", mediaType)
	part, err := w.CreatePart(h)
	if err != nil {
		return nil, "", err
	}
	if _, err := part.Write(image); err != nil {
		return nil, "", err
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return &buf, w.FormDataContentType(), nil
}
