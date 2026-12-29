# Go Time Zone Type

[![Go Reference](https://pkg.go.dev/badge/github.com/min0625/tz.svg)](https://pkg.go.dev/github.com/min0625/tz)
[![codecov](https://codecov.io/gh/min0625/tz/branch/main/graph/badge.svg)](https://codecov.io/gh/min0625/tz)

**English** | [繁體中文](./README.zh-TW.md)

A small Go library providing a `TimeZone` type backed by the IANA time zone database.

## Features

- **Zero value is UTC** — `TimeZone{}` represents UTC. Loading `"UTC"` or an empty string always yields the zero value.
- **IANA names** — accepts any [IANA time zone database](https://www.iana.org/time-zones) name (e.g. `"America/New_York"`). Path spellings that `time.LoadLocation` may accept, such as `"./UTC"`, are [rejected](#accepted-names).
- **No `"Local"`** — the `"Local"` and `"localtime"` time zones, which differ between machines, are always rejected with an error.
- **Equality** — compare values with the `Equal` method; `==` is only reliable against the zero value, since a `TimeZone` holds a `*time.Location` pointer.
- **Rich interface support** — implements `fmt.Stringer`, `sql.Scanner`, `driver.Valuer`, `encoding.TextAppender`, `encoding.TextMarshaler/Unmarshaler`, `encoding.BinaryMarshaler/Unmarshaler`, and `json.Marshaler/Unmarshaler`. A package that uses none of these may lose the time zone without an error; store `z.String()` instead.
- **No dependencies** — built entirely on the standard library.

## Installation

```sh
go get github.com/min0625/tz
```

Requires Go 1.24 or later.

## Quick start

> **Note**: Import `_ "time/tzdata"` to embed the IANA time zone database directly into your binary,
> so it works correctly in environments where system timezone data may be absent (e.g. scratch or Alpine containers).

```go
package main

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/min0625/tz"
)

func main() {
	z, err := tz.LoadTimeZone("America/New_York")
	if err != nil {
		panic(err)
	}

	fmt.Println(z)                                      // America/New_York
	fmt.Println(time.Now().In(z.Location()).Location()) // America/New_York

	// Compare with Equal; == is unreliable for loaded zones.
	other := tz.MustLoadTimeZone("America/New_York")
	fmt.Println(z.Equal(other)) // true

	// UTC is the zero value.
	utc, _ := tz.LoadTimeZone("UTC")
	fmt.Println(utc == tz.TimeZone{}) // true
}
```

## Caveats

### Accepted names

A name is accepted if `time.LoadLocation` can load it, except for these, which return an error:

- `"Local"` and `"localtime"`, in any letter case
- Path spellings, such as `"./localtime"` or `"Etc//UTC"`

This is not a full check against the IANA database. When you validate user input, note that:

- Some systems install extra files that load although they are not IANA names, such as `"posixrules"`. They may fail to load on another machine.
- An empty string is accepted as UTC. If a time zone is required, check for an empty string first.
- When you decode JSON into a new struct, a missing field, `null` and `""` all give UTC, without an error. A `*tz.TimeZone` field is `nil` for the first two, so you can tell them from UTC. To reject all three, decode into a `string`, check that it is not empty, and then call `LoadTimeZone`.
- Letter case depends on where the time zone database is read from. A case-insensitive file system, such as the macOS default, accepts `"utc"` and `"asia/taipei"`; elsewhere, such as on Linux, they are errors. An accepted name keeps that spelling, so `"utc"` is not the zero value, and it may fail to load on another machine.
- Some IANA names are easy to misread: `"Etc/GMT+8"` is 8 hours **behind** UTC.

### Map keys and aliases

- Two `TimeZone` values loaded from the same name are not `==`, so they are different map keys. Key maps by `z.String()` instead.
- `Equal` compares names as loaded, so aliases are not equal: `"Etc/UTC"` and `"UTC"`, or `"Asia/Calcutta"` and `"Asia/Kolkata"`.

### Omitted fields

`omitzero` in JSON, and `omitempty` in YAML packages such as `gopkg.in/yaml.v3`, omit UTC because it is the zero value:

- A `tz.TimeZone` field loses nothing: decoding into a new struct gives UTC again.
- A `*tz.TimeZone` field that points to UTC is omitted too, so it decodes as `nil`. To tell UTC from `nil`, use `omitempty` in JSON, which omits only `nil`, and do not use `omitempty` in YAML.
- Some database packages also treat a zero value as "not set", and may store UTC as `NULL` or as the column default. `github.com/uptrace/bun` does this for some options, such as `nullzero`. `github.com/go-pg/pg` does it for every field, unless you add `use_zero`, for example `pg:"zone,use_zero"`. Check how your package behaves before you use it.

### Nullable columns

As with `int` and `string`, scanning `NULL` into a `TimeZone` returns an error. If the column allows `NULL`, declare the variable or field as one of these types instead:

- `*tz.TimeZone` — `NULL` becomes `nil`.
- `sql.Null[tz.TimeZone]` — `NULL` sets `Valid` to `false`. Check `Valid` before you use `V`, because `V` is UTC for `NULL`.

```go
var z *tz.TimeZone // nil if the column is NULL
err := row.Scan(&z)
```

### Using GORM

UTC is the zero value, so GORM treats it as "not set", as it does `0` or `false`. [Struct conditions](https://gorm.io/docs/query.html), [struct updates](https://gorm.io/docs/update.html) and [`default` tags](https://gorm.io/docs/create.html) all skip it without an error.

- Name the column instead, for example `db.Where("zone = ?", z)` or `db.Model(&a).Update("zone", z)`. Do not set a `default` tag to anything other than UTC.
- `Scan` returns an error for `NULL`, but GORM skips `NULL`, so a new struct gets UTC. Tag the field `gorm:"not null"`, or use `*tz.TimeZone` if the column must allow `NULL`.
- Do not point a field at `&tz.UTCTimeZone`. GORM updates write through the pointer, which can change that global variable.

## Documentation

- API reference: [pkg.go.dev/github.com/min0625/tz](https://pkg.go.dev/github.com/min0625/tz)
- Runnable examples: [time_zone_example_test.go](./time_zone_example_test.go)

## License

See [LICENSE](./LICENSE).
