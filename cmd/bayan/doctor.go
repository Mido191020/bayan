package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Mido191020/bayan/internal/doctor"
)

func runDoctor(args []string) {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	fix := fs.Bool("fix", false, "Safely repair Windows Terminal / VS Code Arabic fallback fonts")
	yes := fs.Bool("yes", false, "Confirm --fix prompts non-interactively")
	_ = fs.Parse(args)

	if *fix {
		if err := doctor.FixFontFiles(doctor.DefaultFixOptions(*yes)); err != nil {
			fmt.Fprintf(os.Stderr, "doctor --fix error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	rep := doctor.Run10Point("en", "")
	for _, c := range rep.Checks {
		fmt.Fprintf(os.Stdout, "[%s] %d. %s: %s\n", c.Status, c.ID, c.Name, c.Detail)
	}
	os.Exit(doctor.Run(os.Stdout))
}
