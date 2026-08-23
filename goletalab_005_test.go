package chi

import (
	"reflect"
	"testing"
)

func TestGoletaChi005(t *testing.T) {
	c := NewRouteContext()
	c.RoutePatterns = []string{"/old"}
	c.Reset()
	if len(c.RoutePatterns) != 0 {
		t.Fatalf("patterns=%v", c.RoutePatterns)
	}
}
