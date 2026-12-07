package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// defaultOptions matches the flag defaults so a spec file can omit keys.
func defaultOptions() Options {
	return Options{From: 0, To: 100, Step: 10}
}

// ReadSpec parses key=value lines into Options. Blank lines and lines that
// start with a hash are skipped; any other key is reported with its line.
func ReadSpec(r io.Reader) (Options, error) {
	opts := defaultOptions()
	scanner := bufio.NewScanner(r)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			return opts, fmt.Errorf("line %d: expected key=value", line)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		number, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return opts, fmt.Errorf("line %d: %q is not a number", line, value)
		}
		switch key {
		case "from":
			opts.From = number
		case "to":
			opts.To = number
		case "step":
			opts.Step = number
		default:
			return opts, fmt.Errorf("line %d: unknown key %q", line, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return opts, err
	}
	return opts, nil
}
