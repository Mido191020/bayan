package main

import (
	"fmt"
	"os"

	"github.com/Mido191020/bayan/internal/doctor"
)

func runDoctor(_ []string) {
	rep := doctor.Run10Point("en", "")
	for _, c := range rep.Checks {
		fmt.Fprintf(os.Stdout, "[%s] %d. %s: %s\n", c.Status, c.ID, c.Name, c.Detail)
	}
	os.Exit(doctor.Run(os.Stdout))
}
