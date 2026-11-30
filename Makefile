-include .env

YEAR ?= 2026
DAY ?= $(shell date +'%-d')
PADDED_DAY := $(shell printf '%02d' $(DAY))
FOLDER_PATH := solutions/day$(PADDED_DAY)
BRANCH_NAME := day$(DAY)-challenge1
AOC := go run ./cmd/aoc
AOC_FLAGS := -year $(YEAR) -day $(DAY)
UV ?= uv

.PHONY: all prompt update-prompt input generate commit-prompt run test test-all bench fmt vet check build-tools help
.PHONY: all-python setup-python generate-python run-python test-python test-all-python check-python

## all: scaffold today's puzzle (prompt + Go skeleton + input) and commit the prompt
all: prompt generate input commit-prompt

## prompt: fetch the puzzle description into $(FOLDER_PATH)/README.md
prompt:
	$(AOC) prompt $(AOC_FLAGS)

## update-prompt: re-fetch the README once part two is unlocked
update-prompt:
	$(AOC) prompt $(AOC_FLAGS) -force

## input: fetch the personal puzzle input (cached, never re-downloaded)
input:
	$(AOC) input $(AOC_FLAGS)

## generate: create main.go and main_test.go from templates/ (never overwrites)
generate:
	$(AOC) generate $(AOC_FLAGS)

## commit-prompt: create the day branch and push the skeleton
commit-prompt:
	git switch -c $(BRANCH_NAME)
	git add $(FOLDER_PATH)
	git commit -m "chore: Add prompt for day $(DAY)"
	git push -u origin $(BRANCH_NAME)

## run: run the solution of DAY against input.txt
run:
	go run ./$(FOLDER_PATH)

## test: run the tests of DAY
test:
	go test -v ./$(FOLDER_PATH)

## test-all: run every test in the repository
test-all:
	go test ./...

## bench: benchmark the solution of DAY against input.txt
bench:
	go test -run '^$$' -bench . -benchmem ./$(FOLDER_PATH)

fmt:
	gofmt -w .

vet:
	go vet ./...

check: fmt vet test-all

## all-python: scaffold today's puzzle with Python instead of Go and commit the prompt
all-python: prompt generate-python input commit-prompt

## setup-python: install Python and development dependencies with uv
setup-python:
	$(UV) sync

## generate-python: create main.py and test_main.py (never overwrites)
generate-python:
	$(AOC) generate $(AOC_FLAGS) -lang python

## run-python: run the Python solution of DAY against input.txt
run-python:
	$(UV) run python $(FOLDER_PATH)/main.py

## test-python: run the Python tests of DAY
test-python:
	$(UV) run pytest -v --import-mode=importlib $(FOLDER_PATH)

## test-all-python: run Python tests for every day
test-all-python:
	$(UV) run pytest -v --import-mode=importlib solutions

## check-python: type-check Python solutions and run all Python tests
check-python:
	$(UV) run pyrefly check solutions
	$(MAKE) test-all-python

## help: list the documented targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## //'
