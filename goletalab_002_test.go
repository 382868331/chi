package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoletaChi002(t *testing.T) {
	seen := false
	mw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { seen = true; next.ServeHTTP(w, r) })
	}
	Chain(mw).HandlerFunc(func(http.ResponseWriter, *http.Request) {}).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if !seen {
		t.Fatal("middleware skipped")
	}
}

func TestGoletaChi002Boundary(t *testing.T) {
	rec := httptest.NewRecorder()
	mw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Header().Set("X-MW", "yes"); next.ServeHTTP(w, r) })
	}
	Chain(mw).HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 204 || rec.Header().Get("X-MW") != "yes" {
		t.Fatalf("code=%d header=%q", rec.Code, rec.Header().Get("X-MW"))
	}
}
