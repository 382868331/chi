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
