# Agent Guidelines

## Overview

`github.com/min0625/tz` is a small, single-file Go library that provides a `TimeZone` type backed by the IANA time zone database.
It has no dependencies beyond the standard library, not even in tests.

## Architecture

- **[time_zone.go](time_zone.go)** — the entire public API: `TimeZone` struct, `UTCTimeZone` sentinel, `LoadTimeZone`, `MustLoadTimeZone`, and method implementations of `Location`, `Equal`, `IsZero`, `LoadString`, `fmt.Stringer`, `sql.Scanner`, `driver.Valuer`, `encoding.TextAppender`, `encoding.TextMarshaler/Unmarshaler`, `encoding.BinaryMarshaler/Unmarshaler`, `json.Marshaler/Unmarshaler`.
- **[time_zone_test.go](time_zone_test.go)** — table-driven unit tests in package `tz_test`. Embeds the IANA database via `_ "time/tzdata"`. Its `TestMain` points `ZONEINFO` at a temporary directory with generated `Localtime` and `utc` files, which make `time.LoadLocation` accept these non-IANA names on every platform. Keep them generated, not in `testdata/`: the `go test` result cache does not track files that the `time` package reads.
- **[time_zone_example_test.go](time_zone_example_test.go)** — runnable `Example*` tests in package `tz_test`.

## Build and Test

```sh
make test        # go test -race -failfast ./...
make test-min-go # make test with the minimum Go version, read from go.mod
make lint        # golangci-lint config verify + run; reports only issues new since NEW_FROM_REV (default HEAD)
make fix         # go mod tidy + lint with auto-fix, same NEW_FROM_REV scope
make check       # every prek hook over all files
```

Tool versions are pinned in [mise.toml](mise.toml) and their checksums in [mise.lock](mise.lock). To upgrade a tool, change its version in `mise.toml`, run `mise lock`, and commit both files; CI fails if they disagree. Dependabot does not cover mise, so these upgrades are manual. `mise.lock` uses format 5: keep `min_version` in `mise.toml` at 2026.11.15 or later, because older releases cannot read it and install tools without checking the checksums. If `mise lock --upgrade` moves the file to a newer format, raise `min_version` to match.

## CI

After changing any `uses:` in [.github/workflows/](.github/workflows/), run `gh actions-lock` and commit `.github/workflows/actions.lock`; never edit that file by hand. It needs `gh auth login`. The dev container installs it; elsewhere, run `gh extension install github/gh-actions-lock` once. `verify-lockfile.yml` checks it.

Dependabot ([.github/dependabot.yml](.github/dependabot.yml)) opens monthly pull requests for action updates: one for all minor and patch updates, and one for each major update. Each also updates `actions.lock`.

Install the tools that hooks need with mise, not from a remote hook repository in [.pre-commit-config.yaml](.pre-commit-config.yaml): prek can build such a hook from source, and CI does not cache the result, so every run would build it again.

## Code Conventions

- **Go version**: 1.24+. Use modern idioms (`any` instead of `interface{}`, no `tt := tt` loop-variable copy).
- **Formatting**: `gofmt`, `gofumpt`, `goimports`, `gci`, `golines` — run `make fix` to auto-apply.
- **Tests**: all tests must be parallel (`t.Parallel()`), except a test that mutates global state such as `time.Local`, which must explain why in a comment. Use table-driven tests. Test package is `tz_test` (black-box).
- **UTC invariant**: `""` and `"UTC"` must produce the zero value `TimeZone{}`. `LoadString` handles `""` itself, before the name checks, because it is not an IANA name. Every other name is resolved by `time.LoadLocation`, which returns `time.UTC` for `"UTC"`; that result must become the zero value. Do not special-case other spellings: where a case-insensitive file system accepts `"utc"`, it loads as a non-zero value named as given, like any other name.
- **`IsZero`**: keep it although `z == TimeZone{}` gives the same answer. `omitempty` in `gopkg.in/yaml.v3` and similar packages skips unexported fields, so without `IsZero` it silently drops every time zone.
- **No Local**: `"Local"` must always be rejected with an error, by name and before calling `time.LoadLocation`. Never detect it by comparing with `time.Local`, because programs may set `time.Local = time.UTC`, which would misclassify `"UTC"` as `"Local"`. `time.Local` must never be stored.
- **Name validation**: the goal is to reject the time zone of the machine, not to check for IANA names. `LoadString` rejects `Local` and `localtime`, ignoring case (`isLocalName`), and path spellings (`path.Clean(s) != s`), because `./localtime` would otherwise get past `isLocalName`. `time.LoadLocation` decides about every other name, including non-IANA files that some systems install, such as `posixrules`, `posix/` and `right/`. Quote the rejected name in the error (`%q`) so that spaces and line breaks in it are visible. Do not embed a list of IANA names: it would go stale and reject new zones.
- **Interfaces**: any new serialisation format must maintain the UTC-as-zero-value invariant. SQL NULL must be rejected explicitly (return an error). JSON `null` follows the Go standard — ignore it and leave the receiver unchanged (see [`encoding/json.Unmarshal`](https://pkg.go.dev/encoding/json#Unmarshal)). The binary form is the IANA name, the same as the text form; do not change it, because users store it.
- **Linting**: golangci-lint is configured in [.golangci.yaml](.golangci.yaml). Key linters: `errcheck`, `staticcheck`, `gosec`, `errorlint`, `testifylint`, `testpackage`, `wsl_v5`. Do not add `//nolint` directives without a clear justification comment.
- **Git hooks**: [prek](https://prek.j178.dev/) runs the hooks in [.pre-commit-config.yaml](.pre-commit-config.yaml), including `lint`, `test` and `test-min-go`, on every commit. `make check` runs them over all files. Install them with `prek install --allow-missing-config` (the devcontainer does this); prefix it with `mise exec --` if mise is not activated in your shell. Commits also need `go`, `golangci-lint` and `gitleaks` on `PATH`, from mise or your own install. Do not edit files until a commit finishes: prek takes unstaged edits out of the working tree while the hooks run, and an edit saved in that time can be lost for good. If a commit was killed and unstaged edits are missing, restore them with `git apply ~/.cache/prek/patches/<file>.patch`.
