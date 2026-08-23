package chi

import (
	"testing"
)

func TestGoletaChi003(t *testing.T) {
	c := NewRouteContext()
	c.URLParams.Add("id", "outer")
	c.URLParams.Add("id", "inner")
	if got := c.URLParam("id"); got != "inner" {
		t.Fatalf("got=%q", got)
	}
}
