package chi

import (
	"testing"
)

func TestGoletaChi006(t *testing.T) {
	c := NewRouteContext()
	c.URLParams.Add("id", "1")
	clone := c.Clone()
	c.URLParams.Keys[0] = "changed"
	if clone.URLParams.Keys[0] != "id" {
		t.Fatalf("keys=%v", clone.URLParams.Keys)
	}
}

func TestGoletaChi006Boundary(t *testing.T) {
	c := NewRouteContext()
	c.URLParams.Add("a", "1")
	c.URLParams.Add("b", "2")
	clone := c.Clone()
	clone.URLParams.Keys[1] = "x"
	if c.URLParams.Keys[1] != "b" {
		t.Fatalf("keys=%v", c.URLParams.Keys)
	}
}
