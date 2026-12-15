package shaper_test

import (
	"fmt"

	"github.com/Mido191020/bayan/pkg/shaper"
)

func ExampleShapeLogical() {
	glyphs := shaper.ShapeLogical([]rune("عرب"))
	fmt.Println(len(glyphs))
	// Output: 3
}
