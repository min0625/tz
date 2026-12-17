# Go 時區型別

[![Go Reference](https://pkg.go.dev/badge/github.com/min0625/tz.svg)](https://pkg.go.dev/github.com/min0625/tz)
[![codecov](https://codecov.io/gh/min0625/tz/branch/main/graph/badge.svg)](https://codecov.io/gh/min0625/tz)

[English](./README.md) | **繁體中文**

為 Go 提供 `TimeZone` 型別的小型函式庫，以 IANA 時區資料庫為基礎。

## 特色

- **零值即 UTC** — `TimeZone{}` 代表 UTC。名稱交由 `time.LoadLocation` 解析，它把 `"UTC"` 和 `""` 視為 UTC，所以載入這兩者必定回傳零值。
- **IANA 名稱** — 接受任何 [IANA 時區資料庫](https://www.iana.org/time-zones) 名稱（例如 `"America/New_York"`）。
- **不支援 `"Local"`** — `"Local"` 時區一律以錯誤拒絕。
- **相等判斷** — 請使用 `Equal` 方法進行比較；由於 `TimeZone` 內含 `*time.Location` 指標，`==` 僅適用於與零值比較。
- **豐富的介面支援** — 實作 `fmt.Stringer`、`sql.Scanner`、`driver.Valuer`、`encoding.TextMarshaler/Unmarshaler` 及 `json.Marshaler/Unmarshaler`。
- **零相依** — 完全建構於標準函式庫之上。

## 安裝

```sh
go get github.com/min0625/tz
```

需要 Go 1.24 或更新版本。

## 快速開始

> **注意**：匯入 `_ "time/tzdata"` 可將 IANA 時區資料庫直接嵌入二進位檔，
> 確保在系統時區資料可能不存在的環境（例如 scratch 或 Alpine 容器）中也能正確運作。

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

	// 請使用 Equal 進行比較；對已載入的時區而言 == 並不可靠。
	other := tz.MustLoadTimeZone("America/New_York")
	fmt.Println(z.Equal(other)) // true

	// UTC 為零值。
	utc, _ := tz.LoadTimeZone("UTC")
	fmt.Println(utc == tz.TimeZone{}) // true
}
```

## 注意事項

### map key 與別名

- 從同一個名稱載入兩次的 `TimeZone` 不會 `==`，當 map key 會變成不同的鍵。請改用 `z.String()` 當 key。
- `Equal` 比對的是載入時的名稱，所以別名不相等，例如 `"Etc/UTC"` 和 `"UTC"`、`"Asia/Calcutta"` 和 `"Asia/Kolkata"`。

### 會略過零值的 ORM

UTC 是零值，所以會略過零值欄位的 ORM（例如 GORM）會把 UTC 當成「沒有填」，而且不會回報錯誤：

| 寫法 | 值為 UTC 時 | 改用 |
|---|---|---|
| `db.Where(&Account{Zone: z})` | 條件被忽略 | `db.Where("zone = ?", z)` |
| `db.Model(&a).Updates(Account{Zone: z})` | 欄位不會更新 | `db.Model(&a).Select("Zone").Updates(Account{Zone: z})` |
| 欄位設了 `default:...` tag | 存成預設值 | 不要在 `TimeZone` 欄位設 `default` |

## 文件

- API 參考文件：[pkg.go.dev/github.com/min0625/tz](https://pkg.go.dev/github.com/min0625/tz)
- 可執行範例：[time_zone_example_test.go](./time_zone_example_test.go)

## 授權

請參閱 [LICENSE](./LICENSE)。
