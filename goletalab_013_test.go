package chi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoletaChi013(t *testing.T) {
	r := NewRouter()
	r.Get("/p", func(w http.ResponseWriter, q *http.Request) {
		if RouteContext(q.Context()).Routes == nil {
			t.Error("routes is nil")
		}
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/p", nil))
}

func TestGoletaChi013Boundary(t *testing.T) {
	r := NewRouter()
	r.Get("/p/{id}", func(w http.ResponseWriter, q *http.Request) {
		if RouteContext(q.Context()).Routes == nil {
			t.Error("routes is nil")
		}
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/p/1", nil))
}
