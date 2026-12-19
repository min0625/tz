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

### 搭配 GORM 使用

UTC 是零值，所以 GORM 會把它當成「沒有填」，就像 `0` 或 `false` 一樣：[struct 條件](https://gorm.io/docs/query.html)、[struct 更新](https://gorm.io/docs/update.html)和 [`default` tag](https://gorm.io/docs/create.html) 都會略過它，而且不會回報錯誤。

- 請明確指定欄位，例如 `db.Where("zone = ?", z)` 或 `db.Model(&a).Update("zone", z)`，也不要把 `default` tag 設成 UTC 以外的值。
- `Scan` 遇到 `NULL` 會回傳錯誤，但 GORM 會略過 `NULL`，所以新的 struct 會得到 UTC。請在欄位加上 `gorm:"not null"`；如果需要允許 `NULL`，請改用 `*tz.TimeZone`。
- 不要把欄位指向 `&tz.UTCTimeZone`，因為 GORM 更新時會透過指標寫入，可能改掉這個全域變數。

## 文件

- API 參考文件：[pkg.go.dev/github.com/min0625/tz](https://pkg.go.dev/github.com/min0625/tz)
- 可執行範例：[time_zone_example_test.go](./time_zone_example_test.go)

## 授權

請參閱 [LICENSE](./LICENSE)。
