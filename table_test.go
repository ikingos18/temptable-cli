package main

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"testing"
)

func TestConvert(t *testing.T) {
	cases := []struct {
		in   float64
		want float64
	}{
		{0, 32},
		{100, 212},
		{-40, -40},
		{37, 98.6},
	}
	for _, tc := range cases {
		if got := Convert(tc.in); math.Abs(got-tc.want) > 1e-9 {
			t.Fatalf("Convert(%g) = %g, want %g", tc.in, got, tc.want)
		}
	}
}

func TestGenerateRowCount(t *testing.T) {
	rows, err := Generate(Options{From: 0, To: 100, Step: 10})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(rows) != 11 {
		t.Fatalf("got %d rows, want 11", len(rows))
	}
	if rows[0].Fahrenheit != 32 || rows[10].Fahrenheit != 212 {
		t.Fatalf("unexpected endpoints: %+v %+v", rows[0], rows[10])
	}
}

func TestGenerateSingleRow(t *testing.T) {
	rows, err := Generate(Options{From: 5, To: 5, Step: 1})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
}

func TestGenerateRejectsZeroStep(t *testing.T) {
	if _, err := Generate(Options{From: 0, To: 10, Step: 0}); !errors.Is(err, ErrStep) {
		t.Fatalf("got %v, want ErrStep", err)
	}
}

func TestGenerateRejectsInvertedRange(t *testing.T) {
	if _, err := Generate(Options{From: 10, To: 0, Step: 1}); err == nil {
		t.Fatal("expected an error for to below from")
	}
}

func TestRenderLayout(t *testing.T) {
	var out bytes.Buffer
	rows := []Row{{Celsius: 0, Fahrenheit: 32}}
	if err := Render(&out, rows); err != nil {
		t.Fatalf("Render: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "Celsius") || !strings.Contains(text, "Fahrenheit") {
		t.Fatalf("missing header: %q", text)
	}
	if !strings.Contains(text, "32.0") {
		t.Fatalf("missing value row: %q", text)
	}
}

func TestReadSpec(t *testing.T) {
	spec := "# winter range\nfrom=-20\nto=20\n\nstep=5\n"
	opts, err := ReadSpec(strings.NewReader(spec))
	if err != nil {
		t.Fatalf("ReadSpec: %v", err)
	}
	if opts.From != -20 || opts.To != 20 || opts.Step != 5 {
		t.Fatalf("unexpected options: %+v", opts)
	}
}

func TestReadSpecDefaults(t *testing.T) {
	opts, err := ReadSpec(strings.NewReader(""))
	if err != nil {
		t.Fatalf("ReadSpec: %v", err)
	}
	want := defaultOptions()
	if opts != want {
		t.Fatalf("got %+v, want %+v", opts, want)
	}
}

func TestReadSpecErrors(t *testing.T) {
	cases := []string{"step", "step=abc", "spread=4"}
	for _, input := range cases {
		if _, err := ReadSpec(strings.NewReader(input)); err == nil {
			t.Fatalf("expected an error for %q", input)
		}
	}
}
