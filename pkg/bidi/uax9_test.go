package bidi

import (
	"reflect"
	"testing"
)

func TestUAX9CoreAndReorder(t *testing.T) {
	// Pure LTR
	idx := ReorderIndices([]rune("hello"), Options{BaseDir: DirAuto})
	if !reflect.DeepEqual(idx, []int{0, 1, 2, 3, 4}) {
		t.Fatalf("pure LTR got %v", idx)
	}

	// Pure RTL (Arabic "مرحبا" = 5 runes)
	idx = ReorderIndices([]rune("مرحبا"), Options{BaseDir: DirAuto})
	if !reflect.DeepEqual(idx, []int{4, 3, 2, 1, 0}) {
		t.Fatalf("pure RTL got %v", idx)
	}

	// Mixed RTL + EN: "مرحبا 123" -> paraLevel 1, "123" stays LTR (6,7,8), "مرحبا" reversed (4..0)
	// Visual order: [6, 7, 8, 5, 4, 3, 2, 1, 0]
	idx = ReorderIndices([]rune("مرحبا 123"), Options{BaseDir: DirAuto})
	if !reflect.DeepEqual(idx, []int{6, 7, 8, 5, 4, 3, 2, 1, 0}) {
		t.Fatalf("mixed RTL+EN got %v", idx)
	}
}
