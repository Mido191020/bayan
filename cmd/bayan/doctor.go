package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Mido191020/bayan/internal/doctor"
)

func runDoctor(args []string) {
	os.Exit(runDoctorWithIO(args, os.Stdout, os.Stderr))
}

func runDoctorWithIO(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fix := fs.Bool("fix", false, "Safely repair Windows Terminal / VS Code Arabic fallback fonts")
	yes := fs.Bool("yes", false, "Confirm --fix prompts non-interactively")
	lang := fs.String("lang", "en", "Diagnostic output language (en|ar)")
	jsonOut := fs.Bool("json", false, "Emit 10-point diagnostic report as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "doctor: unexpected positional arguments: %v\n", fs.Args())
		return 2
	}

	if *fix {
		opts := doctor.DefaultFixOptions(*yes)
		if *jsonOut {
			opts.Out = stderr
		} else {
			opts.Out = stdout
		}
		if err := doctor.FixFontFiles(opts); err != nil {
			fmt.Fprintf(stderr, "doctor --fix error: %v\n", err)
			return 1
		}
		if *jsonOut {
			fmt.Fprintln(stderr, "doctor --fix complete. Re-running diagnostics:")
		} else {
			fmt.Fprintln(stdout, "doctor --fix complete. Re-running diagnostics:")
		}
	}

	rep := doctor.Run10Point(*lang, "")
	if *jsonOut {
		j, err := rep.JSON()
		if err != nil {
			fmt.Fprintf(stderr, "doctor json error: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, j)
		for _, c := range rep.Checks {
			if c.Status == "fail" {
				return 1
			}
		}
		return 0
	}

	for _, c := range rep.Checks {
		fmt.Fprintf(stdout, "[%s] %d. %s: %s\n", c.Status, c.ID, c.Name, c.Detail)
	}
	code := doctor.Run(stdout)
	for _, c := range rep.Checks {
		if c.Status == "fail" && code == 0 {
			code = 1
		}
	}
	return code
}
