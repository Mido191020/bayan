package vt_test

import (
	"fmt"

	"github.com/Mido191020/bayan/pkg/vt"
)

func ExampleIsKittyCSIu() {
	fmt.Println(vt.IsKittyCSIu([]byte("\x1b[97;5u")))
	// Output: true
}
