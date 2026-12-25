package http

import (
	"net/http/httptest"
	"testing"
)

func TestRequestedPageMaxAge(t *testing.T) {
	for _, tc := range []struct {
		query string
		ok    bool
		valid bool
		value int32
	}{
		{"", true, false, 0},
		{"?maxAgeSeconds=0", true, true, 0},
		{"?maxAgeSeconds=60", true, true, 60},
		{"?maxAgeSeconds=-1", false, false, 0},
		{"?maxAgeSeconds=1.5", false, false, 0},
		{"?maxAgeSeconds=2147483648", false, false, 0},
	} {
		t.Run(tc.query, func(t *testing.T) {
			page, ok := requestedPage(httptest.NewRequest("GET", "/v1/deals"+tc.query, nil))
			if ok != tc.ok || page.MaxAgeSeconds.Valid != tc.valid || page.MaxAgeSeconds.Int32 != tc.value {
				t.Fatalf("got page=%+v ok=%v", page, ok)
			}
		})
	}
}
