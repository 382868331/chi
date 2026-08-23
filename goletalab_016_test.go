package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoletaChi016(t *testing.T) {
	r := NewRouter()
	r.Post("/x", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(201) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("POST", "/x", nil))
	if rec.Code != 201 {
		t.Fatalf("code=%d", rec.Code)
	}
}
