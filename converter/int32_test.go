package converter

import (
	"math"
	"testing"
)

func TestSafeInt32(t *testing.T) {
	if got := SafeInt32(42); got != 42 {
		t.Fatalf("expected 42, got %d", got)
	}
	if got := SafeInt32(math.MaxInt32 + 100); got != math.MaxInt32 {
		t.Fatalf("expected MaxInt32, got %d", got)
	}
	if got := SafeInt32(math.MinInt32 - 100); got != math.MinInt32 {
		t.Fatalf("expected MinInt32, got %d", got)
	}
	if SafeInt32Ptr(nil) != nil {
		t.Fatal("expected nil for nil input")
	}
	v := 99
	p := SafeInt32Ptr(&v)
	if p == nil || *p != 99 {
		t.Fatalf("expected pointer to 99, got %v", p)
	}
}
