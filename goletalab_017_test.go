package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoletaChi017(t *testing.T) {
	r := NewRouter()
	r.Put("/x", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("PUT", "/x", nil))
	if rec.Code != 204 {
		t.Fatalf("code=%d", rec.Code)
	}
}

func TestGoletaChi017Boundary(t *testing.T) {
	r := NewRouter()
	r.Put("/item/1", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("updated")) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("PUT", "/item/1", nil))
	if rec.Body.String() != "updated" {
		t.Fatalf("body=%q", rec.Body.String())
	}
}
