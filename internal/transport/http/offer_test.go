package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	model "pricemon/internal/domain"
)

type captureOfferService struct {
	changes model.OfferChanges
}

func (s *captureOfferService) Apply(_ context.Context, _ uuid.UUID, changes model.OfferChanges) (model.OfferBatchResult, error) {
	s.changes = changes
	return model.OfferBatchResult{}, nil
}

func (s *captureOfferService) Get(context.Context, uuid.UUID, model.OfferKey) (model.Offer, error) {
	return model.Offer{}, nil
}

func TestBatchOfferQuantity(t *testing.T) {
	for _, tc := range []struct {
		name     string
		quantity string
		status   int
		want     *int64
	}{
		{name: "known", quantity: `,"quantity":2`, status: http.StatusOK, want: ptrInt64(2)},
		{name: "default", status: http.StatusOK, want: ptrInt64(1)},
		{name: "zero", quantity: `,"quantity":0`, status: http.StatusUnprocessableEntity},
		{name: "negative", quantity: `,"quantity":-1`, status: http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &captureOfferService{}
			req := httptest.NewRequest(http.MethodPost, "/v1/offers/batch", strings.NewReader(`{"set":[{"sku":"item","side":"sell","price":10`+tc.quantity+`}]} `))
			req = req.WithContext(context.WithValue(req.Context(), platformIDKey{}, uuid.New()))
			out := httptest.NewRecorder()
			newOfferHandler(svc).PostBatch(out, req)
			if out.Code != tc.status {
				t.Fatalf("status %d, want %d: %s", out.Code, tc.status, out.Body.String())
			}
			if tc.status == http.StatusOK {
				got := svc.changes.Set[0].Quantity
				if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
					t.Fatalf("quantity %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func ptrInt64(value int64) *int64 { return &value }
