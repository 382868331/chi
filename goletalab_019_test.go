package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoletaChi019(t *testing.T) {
	r := NewRouter()
	r.Handle("GET   /x", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if rec.Code != 204 {
		t.Fatalf("code=%d", rec.Code)
	}
}
