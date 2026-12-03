package http

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/app"
	"lumbung/services/api/internal/modules/capture/internal/domain/importing"
	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/httpserver"
)

type columnDTO struct {
	Index    int      `json:"index"`
	Letter   string   `json:"letter"`
	Header   *string  `json:"header"`
	Samples  []string `json:"samples"`
	Proposed *string  `json:"proposed"`
}

type importDTO struct {
	ID             string      `json:"id"`
	Kind           string      `json:"kind"`
	Sheets         []string    `json:"sheets"`
	Sheet          int         `json:"sheet"`
	HeaderRow      *int        `json:"header_row"`
	MappingGuessed bool        `json:"mapping_guessed"`
	DataRows       int         `json:"data_rows"`
	Columns        []columnDTO `json:"columns"`
	CreatedAt      string      `json:"created_at"`
	ExpiresAt      string      `json:"expires_at"`
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func toImport(v app.ImportView) importDTO {
	out := importDTO{
		ID: v.Import.ID.String(), Kind: v.Import.Kind, Sheets: v.Sheets, Sheet: v.Sheet, Columns: []columnDTO{},
		DataRows:  v.Messages,
		CreatedAt: v.Import.CreatedAt.UTC().Format(time.RFC3339), ExpiresAt: v.Import.ExpiresAt.UTC().Format(time.RFC3339),
	}
	if l := v.Layout; l != nil {
		out.MappingGuessed, out.DataRows = l.Guessed, l.DataRows
		if l.HeaderRow > 0 {
			h := l.HeaderRow
			out.HeaderRow = &h
		}
		for _, c := range l.Columns {
			out.Columns = append(out.Columns, columnDTO{
				Index: c.Index, Letter: sheet.ColumnName(c.Index), Header: strPtr(c.Header), Samples: c.Samples, Proposed: strPtr(c.Proposed),
			})
		}
	}
	return out
}

type groupDTO struct {
	Rows     []int    `json:"rows"`
	ItemRows []int    `json:"item_rows"`
	Draft    draftDTO `json:"draft"`
}

type previewDTO struct {
	Import           importDTO  `json:"import"`
	RowCount         int        `json:"row_count"`
	TransactionCount int        `json:"transaction_count"`
	TotalAmount      int64      `json:"total_amount"`
	IssueRowCount    int        `json:"issue_row_count"`
	Groups           []groupDTO `json:"groups"`
}

func toPreview(v app.ImportView, p importing.Preview) previewDTO {
	out := previewDTO{
		Import: toImport(v), RowCount: p.RowCount, TransactionCount: len(p.Groups), TotalAmount: p.Total.Int64(),
		IssueRowCount: p.IssueRows, Groups: make([]groupDTO, 0, len(p.Groups)),
	}
	for _, g := range p.Groups {
		out.Groups = append(out.Groups, groupDTO{Rows: g.Rows, ItemRows: g.ItemRows, Draft: toDraft(g.Draft)})
	}
	return out
}

func importID(w http.ResponseWriter, r *http.Request) (ids.ID, bool) {
	id, err := ids.Parse(chi.URLParam(r, "importId"))
	if err != nil {
		httpserver.WriteError(w, r, apperr.NotFound())
		return ids.ID{}, false
	}
	return id, true
}

// startImport is startImport (SRS-IMP-001..004): the body is the file or the pasted text.
func (h *Handlers) startImport(w http.ResponseWriter, r *http.Request) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			httpserver.WriteError(w, r, apperr.Validation(apperr.FieldError{Field: "source", Code: "too_large"}))
			return
		}
		httpserver.WriteError(w, r, apperr.Validation(apperr.FieldError{Field: "source", Code: "unreadable"}))
		return
	}
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	v, err := h.StartImport.Execute(r.Context(), a, mediaType, body)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/households/"+a.HouseholdID.String()+"/imports/"+v.Import.ID.String())
	httpserver.WriteJSON(w, http.StatusCreated, toImport(v))
}

// getImport is getImport: the mapping step of one sheet.
func (h *Handlers) getImport(w http.ResponseWriter, r *http.Request) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	id, ok := importID(w, r)
	if !ok {
		return
	}
	sheetIndex := 0
	if s := r.URL.Query().Get("sheet"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			httpserver.WriteError(w, r, apperr.Validation(apperr.FieldError{Field: "sheet", Code: "invalid_format"}))
			return
		}
		sheetIndex = n
	}
	v, err := h.GetImport.Execute(r.Context(), a, id, sheetIndex)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toImport(v))
}

// previewImport is previewImport (SRS-IMP-005): nothing is stored.
func (h *Handlers) previewImport(w http.ResponseWriter, r *http.Request) {
	a, ok := auth.ActorFrom(r.Context())
	if !ok {
		httpserver.WriteError(w, r, apperr.NotFound())
		return
	}
	id, ok := importID(w, r)
	if !ok {
		return
	}
	var in struct {
		Sheet       int       `json:"sheet"`
		Mapping     []*string `json:"mapping"`
		DefaultDate *string   `json:"default_date"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	cmd := app.PreviewCmd{Sheet: in.Sheet}
	if in.Sheet < 0 {
		httpserver.WriteError(w, r, apperr.Validation(apperr.FieldError{Field: "sheet", Code: "invalid_format"}))
		return
	}
	if in.Mapping != nil {
		cmd.Mapping = make([]string, len(in.Mapping))
		for i, m := range in.Mapping {
			if m != nil {
				cmd.Mapping[i] = *m
			}
		}
	}
	if in.DefaultDate != nil {
		d, err := calendar.ParseDate(*in.DefaultDate)
		if err != nil {
			httpserver.WriteError(w, r, apperr.Validation(apperr.FieldError{Field: "default_date", Code: "invalid_format"}))
			return
		}
		cmd.DefaultDate = &d
	}
	v, p, err := h.PreviewImport.Execute(r.Context(), a, id, cmd)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toPreview(v, p))
}
