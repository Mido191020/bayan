package bidi_test

import (
	"fmt"

	"github.com/Mido191020/bayan/pkg/bidi"
)

func ExampleReorderIndices() {
	runes := []rune("abc")
	order := bidi.ReorderIndices(runes, bidi.Options{})
	fmt.Println(order)
	// Output: [0 1 2]
}
