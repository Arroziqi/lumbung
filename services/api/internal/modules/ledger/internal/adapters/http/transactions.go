package http

import (
	"net/http"
	"time"

	"lumbung/services/api/internal/modules/ledger/internal/app"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
	"lumbung/services/api/internal/platform/httpserver"
)

type itemInput struct {
	Name      string  `json:"name"`
	Quantity  string  `json:"quantity"`
	Unit      *string `json:"unit"`
	UnitPrice *int64  `json:"unit_price"`
	LineTotal *int64  `json:"line_total"`
}

type categoryRef struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Icon     *string `json:"icon"`
	Color    *string `json:"color"`
	Archived bool    `json:"archived"`
}

type userRef struct {
	ID        string  `json:"id"`
	FullName  string  `json:"full_name"`
	AvatarURL *string `json:"avatar_url"`
}

type itemDTO struct {
	ID         string `json:"id"`
	Position   int    `json:"position"`
	Name       string `json:"name"`
	Quantity   string `json:"quantity"`
	Unit       string `json:"unit"`
	PriceBasis string `json:"price_basis"`
	UnitPrice  int64  `json:"unit_price"`
	Subtotal   int64  `json:"subtotal"`
}

type transactionDTO struct {
	ID              string      `json:"id"`
	Type            string      `json:"type"`
	Source          string      `json:"source"`
	Category        categoryRef `json:"category"`
	TransactionDate string      `json:"transaction_date"`
	Description     *string     `json:"description"`
	Notes           *string     `json:"notes"`
	TotalAmount     int64       `json:"total_amount"`
	Items           []itemDTO   `json:"items"`
	Version         int         `json:"version"`
	CreatedBy       userRef     `json:"created_by"`
	UpdatedBy       userRef     `json:"updated_by"`
	CanModify       bool        `json:"can_modify"`
	CreatedAt       string      `json:"created_at"`
	UpdatedAt       string      `json:"updated_at"`
}

func toCategoryRef(c domain.Category) categoryRef {
	return categoryRef{ID: c.ID.String(), Name: c.Name, Icon: c.Icon, Color: c.Color, Archived: c.Archived()}
}

func toTransaction(v app.TransactionView) transactionDTO {
	items := make([]itemDTO, 0, len(v.Items))
	for _, it := range v.Items {
		items = append(items, itemDTO{
			ID: it.ID.String(), Position: it.Position, Name: it.Name, Quantity: it.Quantity.String(), Unit: it.Unit,
			PriceBasis: it.PriceBasis, UnitPrice: it.UnitPrice.Int64(), Subtotal: it.Subtotal.Int64(),
		})
	}
	return transactionDTO{
		ID: v.ID.String(), Type: "expense", Source: "web", Category: toCategoryRef(v.Category), TransactionDate: v.Date.String(),
		Description: v.Description, Notes: v.Notes, TotalAmount: v.Total.Int64(), Items: items, Version: v.Version,
		CreatedBy: userRef{ID: v.Transaction.CreatedBy.String(), FullName: v.CreatedBy.FullName, AvatarURL: v.CreatedBy.AvatarURL},
		UpdatedBy: userRef{ID: v.Transaction.UpdatedBy.String(), FullName: v.UpdatedBy.FullName, AvatarURL: v.UpdatedBy.AvatarURL},
		CanModify: v.CanModify,
		CreatedAt: v.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: v.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toItems(in []itemInput) []domain.ItemInput {
	out := make([]domain.ItemInput, 0, len(in))
	for _, x := range in {
		out = append(out, domain.ItemInput{Name: x.Name, Quantity: x.Quantity, Unit: x.Unit, UnitPrice: x.UnitPrice, LineTotal: x.LineTotal})
	}
	return out
}

// record is recordTransaction. Client-sent subtotal/total_amount are not decoded at all
// (SRS-TRX-005): the server computes every amount.
func (h *Handlers) record(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(w, r)
	if !ok {
		return
	}
	var in struct {
		CategoryID      string      `json:"category_id"`
		TransactionDate string      `json:"transaction_date"`
		Description     *string     `json:"description"`
		Notes           *string     `json:"notes"`
		Items           []itemInput `json:"items"`
	}
	if err := httpserver.DecodeJSON(r, &in); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	v, err := h.Record.Execute(r.Context(), a, app.RecordCmd{
		CategoryID: in.CategoryID, Items: toItems(in.Items),
		Header: domain.HeaderInput{Date: in.TransactionDate, Description: in.Description, Notes: in.Notes},
	})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/households/"+a.HouseholdID.String()+"/transactions/"+v.ID.String())
	httpserver.WriteJSON(w, http.StatusCreated, toTransaction(v))
}
