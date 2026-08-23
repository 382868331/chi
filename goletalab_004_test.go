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

func TestGoletaChi004Boundary(t *testing.T) {
	ctx := context.WithValue(context.Background(), RouteCtxKey, NewRouteContext())
	if got := URLParamFromCtx(ctx, "missing"); got != "" {
		t.Fatalf("got=%q", got)
	}
}
