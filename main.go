package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("temptable", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	from := flags.Float64("from", 0, "first Celsius value")
	to := flags.Float64("to", 100, "last Celsius value")
	step := flags.Float64("step", 10, "increment between rows")
	spec := flags.String("spec", "", "path to a spec file that replaces the flags")
	if err := flags.Parse(args); err != nil {
		return err
	}

	opts := Options{From: *from, To: *to, Step: *step}
	if *spec != "" {
		file, err := os.Open(*spec)
		if err != nil {
			return err
		}
		defer file.Close()
		parsed, err := ReadSpec(file)
		if err != nil {
			return err
		}
		opts = parsed
	}

	rows, err := Generate(opts)
	if err != nil {
		return err
	}
	return Render(stdout, rows)
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "temptable:", err)
		os.Exit(1)
	}
}
