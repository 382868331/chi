package chi

import (
	"testing"
)

func TestGoletaChi011(t *testing.T) {
	var p RouteParams
	p.Add("id", "42")
	if p.Keys[0] != "id" || p.Values[0] != "42" {
		t.Fatalf("keys=%v values=%v", p.Keys, p.Values)
	}
}
