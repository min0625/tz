# Go Time Zone Type

[![Go Reference](https://pkg.go.dev/badge/github.com/min0625/tz.svg)](https://pkg.go.dev/github.com/min0625/tz)
[![codecov](https://codecov.io/gh/min0625/tz/branch/main/graph/badge.svg)](https://codecov.io/gh/min0625/tz)

**English** | [繁體中文](./README.zh-TW.md)

A small Go library providing a `TimeZone` type backed by the IANA time zone database.

## Features

- **Zero value is UTC** — `TimeZone{}` represents UTC. Names are resolved by `time.LoadLocation`, which treats `"UTC"` and `""` as UTC, so loading either always yields the zero value.
- **IANA names** — accepts any [IANA time zone database](https://www.iana.org/time-zones) name (e.g. `"America/New_York"`).
- **No `"Local"`** — the `"Local"` time zone is always rejected with an error.
- **Equality** — compare values with the `Equal` method; `==` is only reliable against the zero value, since a `TimeZone` holds a `*time.Location` pointer.
- **Rich interface support** — implements `fmt.Stringer`, `sql.Scanner`, `driver.Valuer`, `encoding.TextMarshaler/Unmarshaler`, and `json.Marshaler/Unmarshaler`.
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

### Map keys and aliases

- Two `TimeZone` values loaded from the same name are not `==`, so they are different map keys. Key maps by `z.String()` instead.
- `Equal` compares names as loaded, so aliases are not equal: `"Etc/UTC"` and `"UTC"`, or `"Asia/Calcutta"` and `"Asia/Kolkata"`.

### ORMs that skip zero values

UTC is the zero value, so ORMs that skip zero-valued fields, such as GORM, treat UTC as "not set" and return no error:

| Code | When the value is UTC | Use instead |
|---|---|---|
| `db.Where(&Account{Zone: z})` | The condition is dropped | `db.Where("zone = ?", z)` |
| `db.Model(&a).Updates(Account{Zone: z})` | The column is not updated | `db.Model(&a).Select("Zone").Updates(Account{Zone: z})` |
| A `default:...` tag on the column | The default is stored | No `default` tag on `TimeZone` columns |

## Documentation

- API reference: [pkg.go.dev/github.com/min0625/tz](https://pkg.go.dev/github.com/min0625/tz)
- Runnable examples: [time_zone_example_test.go](./time_zone_example_test.go)

## License

See [LICENSE](./LICENSE).
