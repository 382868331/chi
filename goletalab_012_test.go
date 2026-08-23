package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoletaChi012(t *testing.T) {
	r := NewRouter()
	r.Get("/ok", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/ok", nil))
	if rec.Code != 204 {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestGoletaChi012Boundary(t *testing.T) {
	r := NewRouter()
	r.Post("/ok", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(201) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("POST", "/ok", nil))
	if rec.Code != 201 {
		t.Fatalf("code=%d", rec.Code)
	}
}
