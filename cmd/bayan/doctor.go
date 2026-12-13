package main

import (
	"os"

	"github.com/Mido191020/bayan/internal/doctor"
)

func runDoctor(_ []string) {
	os.Exit(doctor.Run(os.Stdout))
}
