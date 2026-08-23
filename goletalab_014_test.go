package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoletaChi014(t *testing.T) {
	r := NewRouter()
	r.Method("get", "/x", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if rec.Code != 204 {
		t.Fatalf("code=%d", rec.Code)
	}
}
