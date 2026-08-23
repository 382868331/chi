package chi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGoletaChi001(t *testing.T) {
	order := ""
	mw := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { order += name; next.ServeHTTP(w, r) })
		}
	}
	h := Chain(mw("a"), mw("b")).HandlerFunc(func(http.ResponseWriter, *http.Request) { order += "e" })
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if order != "abe" {
		t.Fatalf("order=%q", order)
	}
}

func TestGoletaChi001Boundary(t *testing.T) {
	order := ""
	mw := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order += name
				next.ServeHTTP(w, r)
				order += strings.ToUpper(name)
			})
		}
	}
	h := Chain(mw("a"), mw("b")).HandlerFunc(func(http.ResponseWriter, *http.Request) { order += "e" })
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if order != "abeBA" {
		t.Fatalf("order=%q", order)
	}
}
