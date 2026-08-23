package chi

import (
	"testing"
)

func TestGoletaChi008(t *testing.T) {
	c := NewRouteContext()
	c.RoutePatterns = []string{"/a"}
	clone := c.Clone()
	c.RoutePatterns[0] = "/b"
	if clone.RoutePatterns[0] != "/a" {
		t.Fatalf("patterns=%v", clone.RoutePatterns)
	}
}
