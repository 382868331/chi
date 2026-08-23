package chi

import (
	"testing"
)

func TestGoletaChi010(t *testing.T) {
	c := NewRouteContext()
	c.RoutePatterns = []string{"/a/*/*/b"}
	if got := c.RoutePattern(); got != "/a/b" {
		t.Fatalf("got=%q", got)
	}
}

func TestGoletaChi010Boundary(t *testing.T) {
	c := NewRouteContext()
	c.RoutePatterns = []string{"/a/*/*/*/b"}
	if got := c.RoutePattern(); got != "/a/b" {
		t.Fatalf("got=%q", got)
	}
}
