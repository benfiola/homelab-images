set shell := ["bash", "-euo", "pipefail", "-c"]
set positional-arguments

default:
    just --list

# download go modules
install:
    go mod download

# vet, gofmt-check and verify pins
check:
    go vet ./...
    test -z "$(gofmt -l .)"
    go run ./scripts pins check

# release tooling (see scripts/main.go): just plan, just build <component> <version>, ...
plan *args:
    go run ./scripts plan "$@"

tag *args:
    go run ./scripts tag "$@"

build *args:
    go run ./scripts build "$@"

publish *args:
    go run ./scripts publish "$@"

release *args:
    go run ./scripts release "$@"

# pinned cli tools (see pins.json): just pins set controller-gen 0.23.0
pins *args:
    go run ./scripts pins "$@"
