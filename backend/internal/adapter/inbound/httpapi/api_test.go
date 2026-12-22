package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestRejectCrossOrigin(t *testing.T) {
	api := New(nil, nil, nil)
	for _, origin := range []string{"https://example.com", "http://localhost:9999", "null"} {
		r := httptest.NewRequest("POST", "http://localhost:8080/api/v1/session", nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Errorf("origin %s got %d", origin, w.Code)
		}
	}
}
