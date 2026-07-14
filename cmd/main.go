package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/ahm3di/most-active-cookie/internal/cookie"
)

const programName = "most-active-cookie"

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet(programName, flag.ContinueOnError)
	filename := fs.String("f", "", "path to cookie log file (required)")
	dateStr := fs.String("d", "", "date in YYYY-MM-DD format (required)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return fmt.Errorf("parsing flags: %w", err)
	}

	if *filename == "" || *dateStr == "" {
		fs.Usage()
		return fmt.Errorf("both -f and -d are required")
	}

	targetDate, err := cookie.ParseDate(*dateStr)
	if err != nil {
		return err
	}

	file, err := os.Open(*filename)
	if err != nil {
		return fmt.Errorf("opening file: %w", err)
	}
	defer file.Close()

	result, err := cookie.MostActiveForDate(file, targetDate)
	if err != nil {
		return fmt.Errorf("analysing file: %w", err)
	}

	for _, cookieName := range result {
		fmt.Fprintln(out, cookieName)
	}

	return nil
}
