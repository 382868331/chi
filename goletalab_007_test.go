package chi

import (
	"testing"
)

func TestGoletaChi007(t *testing.T) {
	c := NewRouteContext()
	c.URLParams.Add("id", "1")
	clone := c.Clone()
	c.URLParams.Values[0] = "2"
	if clone.URLParams.Values[0] != "1" {
		t.Fatalf("values=%v", clone.URLParams.Values)
	}
}
