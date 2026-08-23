package chi

import (
	"context"
	"testing"
)

func TestGoletaChi004(t *testing.T) {
	if got := URLParamFromCtx(context.Background(), "id"); got != "" {
		t.Fatalf("got=%q", got)
	}
}
