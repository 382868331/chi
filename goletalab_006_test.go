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
