package cfglayer_test

import (
	"context"
	"errors"
	"testing"

	cl "github.com/LYH2263/go-cfglayer"
)

func TestBug05_DuplicateLayerReject(t *testing.T) {
	m := newMerger(t)
	push(t, m, "dup", map[string]string{"a": "1"})
	err := m.PushLayer(context.Background(), cl.Layer{ID: "dup", Values: map[string]string{"a": "2"}})
	if err == nil {
		t.Fatal("want duplicate")
	}
	if !errors.Is(err, cl.ErrDuplicateLayer) {
		t.Fatalf("got %v", err)
	}
}
