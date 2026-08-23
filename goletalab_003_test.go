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

func TestGoletaChi003Boundary(t *testing.T) {
	c := NewRouteContext()
	c.URLParams.Add("lang", "zh")
	c.URLParams.Add("id", "42")
	c.URLParams.Add("lang", "en")
	if got := c.URLParam("lang"); got != "en" {
		t.Fatalf("got=%q", got)
	}
}
