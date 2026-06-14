# fib-range-go

A small Go exercise in generating Fibonacci numbers with `math/big`, so the
sequence keeps going well past the 64-bit ceiling. The CLI stays plain: a
count, an optional ceiling, and text output that is easy to diff.

Motivation: most tutorial versions overflow around F(93). Using `math/big`
removes that wall and gives the table tests something worth asserting.

## Behaviour

- Terms start at F(0) = 0 and follow the usual recurrence.
- `--limit N` keeps every term up to and including N, then stops.
- `--limit 0` therefore prints a single term.
- A negative count is rejected with exit code 2.
- `--sum` appends the total of the emitted terms on its own line.
- Output is space separated unless `--sep` changes the joiner.

## Usage

    go run . 100 --limit 50

    0 1 1 2 3 5 8 13 21 34

Adding the sum:

    go run . 10 --sum

Build a binary when a script needs one:

    go build -o fib .
    ./fib 20 --sep ", "

Clone with `git clone https://github.com/aylor811/fib-range-go` to
keep a local working copy.

## Edge cases worth knowing

- Zero terms prints an empty line, not an error.
- `--limit` accepts arbitrarily long decimal strings; parsing uses `big.Int`.
- Flags may sit before or after the count, and `--limit=N` also works.
- Unknown flags exit 2 before any sequence work happens.

## Tests

    go test ./...

The suite is table driven: each case lists arguments, the expected exit code,
and the expected stdout fragment.

## Caveats

No memoisation, so each run rebuilds the sequence from zero.
