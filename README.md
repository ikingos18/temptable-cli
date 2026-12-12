# temptable-cli

Print a Celsius to Fahrenheit table with a configurable step. Values come from
flags or a small spec file, and rows are streamed through a buffered writer.

## Quick start

```
go run . --from 0 --to 100 --step 10
```

```
  Celsius   Fahrenheit
--------- ------------
      0.0         32.0
     10.0         50.0
     20.0         68.0
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--from` | `0` | first Celsius value |
| `--to` | `100` | last Celsius value, inclusive |
| `--step` | `10` | increment between rows, must be above zero |
| `--spec` | none | path to a spec file, replaces the flag values |

Spec files hold one `key=value` pair per line. The keys are `from`, `to` and
`step`. Blank lines and lines beginning with `#` are skipped, and an unknown
key stops the run with an error naming the line.

```
# winter range
from=-20
to=20
step=5
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | table printed |
| `1` | bad flag, bad spec line, or `to` below `from` |

## Output format

The header and rule always print. Each row puts Celsius in a nine column field
and Fahrenheit in a twelve column field, both rounded to one decimal.

## Install

```
go install github.com/ikingos18/temptable-cli@latest
```

## Tests

```
go test ./...
```

## Limits

Repeated addition of the step can drift in the last digit for very long ranges;
keep tables under a few thousand rows.
