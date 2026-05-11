package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
)

const usageText = `fib prints Fibonacci numbers with big integer support.

usage:
  fib <count> [--limit N] [--sep TEXT] [--sum]

flags:
  --limit N    keep terms up to N, then stop
  --sep TEXT   join terms with TEXT (default " ")
  --sum        print the total of the emitted terms

examples:
  fib 100 --limit 50
  fib 10 --sep ", "`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run keeps the CLI testable: no global state, explicit writers.
func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "fib: %v\n\n%s\n", err, usageText)
		return 2
	}
	if opts.showHelp {
		fmt.Fprintln(stdout, usageText)
		return 0
	}
	terms, err := NewSequence(opts.limit).Generate(opts.count)
	if err != nil {
		fmt.Fprintf(stderr, "fib: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, Render(terms, opts.sep))
	if opts.withSum {
		fmt.Fprintf(stdout, "sum: %s\n", Sum(terms))
	}
	return 0
}

type options struct {
	count    int
	limit    *big.Int
	sep      string
	withSum  bool
	showHelp bool
}

func parseArgs(args []string) (options, error) {
	opts := options{sep: " "}
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			opts.showHelp = true
		case arg == "--sum":
			opts.withSum = true
		case arg == "--limit" || arg == "--sep":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%s needs a value", arg)
			}
			i++
			if err := setOption(&opts, arg, args[i]); err != nil {
				return opts, err
			}
		case strings.HasPrefix(arg, "--limit="), strings.HasPrefix(arg, "--sep="):
			name, value, _ := strings.Cut(arg, "=")
			if err := setOption(&opts, name, value); err != nil {
				return opts, err
			}
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if opts.showHelp {
		return opts, nil
	}
	if len(positional) != 1 {
		return opts, fmt.Errorf("count is required: fib <count> [--limit N]")
	}
	count, err := strconv.Atoi(positional[0])
	if err != nil || count < 0 {
		return opts, fmt.Errorf("count must be a non-negative integer, got %q", positional[0])
	}
	opts.count = count
	return opts, nil
}

func setOption(opts *options, name, value string) error {
	switch name {
	case "--limit":
		limit, err := ParseLimit(value)
		if err != nil {
			return err
		}
		opts.limit = limit
	case "--sep":
		opts.sep = value
	default:
		return fmt.Errorf("unknown flag %q", name)
	}
	return nil
}
