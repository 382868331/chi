package chi

import (
	"testing"
)

func TestGoletaChi009(t *testing.T) {
	c := NewRouteContext()
	c.RoutePatterns = []string{"/api/"}
	if got := c.RoutePattern(); got != "/api" {
		t.Fatalf("got=%q", got)
	}
}

func TestGoletaChi009Boundary(t *testing.T) {
	c := NewRouteContext()
	c.RoutePatterns = []string{"/api/", "/v1/"}
	if got := c.RoutePattern(); got != "/api//v1" {
		t.Fatalf("got=%q", got)
	}
}
