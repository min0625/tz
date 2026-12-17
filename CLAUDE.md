# Project Guidelines

## Overview

`github.com/min0625/tz` is a small, single-file Go library that provides a `TimeZone` type backed by the IANA time zone database.
It has no external dependencies beyond the standard library (test-only dependency: `testify`).

## Architecture

- **[time_zone.go](time_zone.go)** — the entire public API: `TimeZone` struct, `UTCTimeZone` sentinel, `LoadTimeZone`, and method implementations of `Location`, `LoadString`, `fmt.Stringer`, `sql.Scanner`, `driver.Valuer`, `encoding.TextMarshaler/Unmarshaler`, `json.Marshaler/Unmarshaler`.
- **[time_zone_test.go](time_zone_test.go)** — table-driven unit tests in package `tz_test`. Embeds the IANA database via `_ "time/tzdata"`.
- **[time_zone_example_test.go](time_zone_example_test.go)** — runnable `Example*` tests in package `tz_test`.

## Build and Test

```sh
make test    # go test -race -failfast ./...
make lint    # golangci-lint config verify + golangci-lint run
make fix     # lint with auto-fix
make check   # check-tidy + lint + test
```

## Code Conventions

- **Go version**: 1.24+. Use modern idioms (`any` instead of `interface{}`, no `tt := tt` loop-variable copy).
- **Formatting**: `gofmt`, `gofumpt`, `goimports`, `gci`, `golines` — run `make fix` to auto-apply.
- **Tests**: all tests must be parallel (`t.Parallel()`), except a test that mutates global state such as `time.Local`, which must explain why in a comment. Use table-driven tests. Test package is `tz_test` (black-box).
- **UTC invariant**: names are resolved by `time.LoadLocation`, which returns `time.UTC` for `"UTC"` and `""`; that result must produce the zero value `TimeZone{}`.
- **No Local**: `"Local"` must always be rejected with an error, by name and before calling `time.LoadLocation`. Never detect it by comparing with `time.Local`, because programs may set `time.Local = time.UTC`, which would misclassify `"UTC"` as `"Local"`. `time.Local` must never be stored.
- **Interfaces**: any new serialisation format must maintain the UTC-as-zero-value invariant. SQL NULL must be rejected explicitly (return an error). JSON `null` follows the Go standard — ignore it and leave the receiver unchanged (see [`encoding/json.Unmarshaler`](https://pkg.go.dev/encoding/json#Unmarshaler)).
- **Linting**: golangci-lint is configured in [.golangci.yaml](.golangci.yaml). Key linters: `errcheck`, `staticcheck`, `gosec`, `errorlint`, `testifylint`, `testpackage`, `wsl_v5`. Do not add `//nolint` directives without a clear justification comment.
