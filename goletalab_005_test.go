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

func TestGoletaChi005Boundary(t *testing.T) {
	c := NewRouteContext()
	c.RoutePatterns = []string{"/a", "/b"}
	c.Reset()
	c.RoutePatterns = append(c.RoutePatterns, "/new")
	if !reflect.DeepEqual(c.RoutePatterns, []string{"/new"}) {
		t.Fatalf("patterns=%v", c.RoutePatterns)
	}
}
