package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoletaChi020(t *testing.T) {
	RegisterMethod("PROPFIND")
	r := NewRouter()
	r.MethodFunc("propfind", "/x", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(207) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("PROPFIND", "/x", nil))
	if rec.Code != 207 {
		t.Fatalf("code=%d", rec.Code)
	}
}
