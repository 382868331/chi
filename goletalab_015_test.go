package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoletaChi015(t *testing.T) {
	r := NewRouter()
	r.Get("/x", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if rec.Code != 204 {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestGoletaChi015Boundary(t *testing.T) {
	r := NewRouter()
	r.Get("/y", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/y", nil))
	if rec.Body.String() != "ok" {
		t.Fatalf("body=%q", rec.Body.String())
	}
}
