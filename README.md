[![License: CC BY-SA 4.0](https://licensebuttons.net/l/by-sa/4.0/80x15.png)](https://creativecommons.org/licenses/by-sa/4.0/)

# Advent of Code - 2026

Hello there! Welcome to the 2026 solutions of Advent of Code, this year in **Go**!

## Setup

1. Install Go (see `go.mod` for the version).
2. Grab the `session` cookie from adventofcode.com (browser dev tools) and store it:

   ```sh
   echo 'your-session-cookie' > .session-cookie   # or: export AOC_SESSION=...
   ```

## Daily workflow

```sh
make            # fetch prompt + generate Go skeleton + fetch input + branch/commit/push
make test       # go test ./solutions/dayNN
make run        # go run ./solutions/dayNN
make update-prompt  # after part one: refresh README.md with part two
make bench      # benchmark against the real input
```

### Optional Python workflow

Go remains the default. Install [uv](https://docs.astral.sh/uv/) to use Python
(the version and dependencies are defined in `pyproject.toml`):

```sh
make setup-python                 # install Python and dependencies
make all-python DAY=7             # fetch + scaffold Python + branch/commit/push
# Or add Python to an already-scaffolded day without any Git operations:
make generate-python DAY=7        # creates main.py + test_main.py, preserves existing files
make test-python DAY=7
make run-python DAY=7
make test-all-python              # test all Python days
make check-python                 # pyrefly type checking + all Python tests
```

Python and Go solutions can coexist in the same day folder and share `input.txt`
and `README.md`. Python tests read the example fenced block from the README;
set `EXAMPLE_BLOCK` and the expected answers in `test_main.py`.
Like the Go skeleton, the first test has a placeholder answer and part two is skipped.

Every target defaults to today; pick another day with `make <target> DAY=7`.
The underlying CLI can be used directly: `go run ./cmd/aoc <prompt|input|generate|all> -day 7`
(add `-lang python` to generate Python instead of Go).

## Layout

```
cmd/aoc/          CLI: fetch prompt (HTML -> markdown), fetch input, generate skeleton
templates/        text/template skeletons for Go and Python solutions/tests
solutions/dayNN/  one `package main` per day (README.md and input.txt are git-ignored)
utils/
  aoc/            input loading, README example extraction (```-blocks or line ranges)
  parse/          Ints, MustAtoi, Blocks, Digits, Submatches, All
  fn/             Map, Filter, Reduce, Sum, Flatten, ApplyN, Transpose, GCD/LCM, Mod...
  grid/           Point, Direction, byte Grid (neighbours, rows/columns/diagonals)
  set/            generic Set
  pq/             generic min priority queue (Dijkstra / A*)
```

Tests pick the example from the day's `README.md`: set `exampleBlock` in
`main_test.go` to the index of the fenced block containing the example input.
