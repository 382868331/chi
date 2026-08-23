package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoletaChi018(t *testing.T) {
	order := ""
	mw := func(s string) func(http.Handler) http.Handler {
		return func(n http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { order += s; n.ServeHTTP(w, r) })
		}
	}
	r := NewRouter()
	r.Use(mw("a"), mw("b"))
	r.Get("/", func(http.ResponseWriter, *http.Request) { order += "h" })
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if order != "abh" {
		t.Fatalf("order=%q", order)
	}
}
