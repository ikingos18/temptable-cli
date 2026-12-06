package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	celsiusWidth    = 9
	fahrenheitWidth = 12
)

// ErrStep is returned when the requested step is zero or negative.
var ErrStep = errors.New("step must be greater than zero")

// Options describes the range requested on the command line.
type Options struct {
	From float64
	To   float64
	Step float64
}

// Validate reports whether the range can be walked.
func (o Options) Validate() error {
	if o.Step <= 0 {
		return ErrStep
	}
	if o.To < o.From {
		return fmt.Errorf("to (%g) must not be below from (%g)", o.To, o.From)
	}
	return nil
}

// Row is a single converted temperature.
type Row struct {
	Celsius    float64
	Fahrenheit float64
}

// Convert turns a Celsius reading into Fahrenheit.
func Convert(celsius float64) float64 {
	return celsius*9/5 + 32
}

// Generate walks the range in steps and returns one row per value.
func Generate(opts Options) ([]Row, error) {
	if err := opts.Validate(); err != nil {
		return nil, err
	}
	rows := make([]Row, 0, 16)
	for value := opts.From; value <= opts.To+1e-9; value += opts.Step {
		rows = append(rows, Row{Celsius: value, Fahrenheit: Convert(value)})
	}
	return rows, nil
}

// Render writes the table through a buffered writer.
func Render(w io.Writer, rows []Row) error {
	buf := bufio.NewWriter(w)
	fmt.Fprintf(buf, "%*s %*s\n", celsiusWidth, "Celsius", fahrenheitWidth, "Fahrenheit")
	fmt.Fprintf(buf, "%s %s\n", strings.Repeat("-", celsiusWidth), strings.Repeat("-", fahrenheitWidth))
	for _, row := range rows {
		if _, err := fmt.Fprintf(buf, "%*.1f %*.1f\n", celsiusWidth, row.Celsius, fahrenheitWidth, row.Fahrenheit); err != nil {
			return err
		}
	}
	return buf.Flush()
}
