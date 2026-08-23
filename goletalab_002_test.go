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
