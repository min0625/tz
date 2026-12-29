# Go 時區型別

[![Go Reference](https://pkg.go.dev/badge/github.com/min0625/tz.svg)](https://pkg.go.dev/github.com/min0625/tz)
[![codecov](https://codecov.io/gh/min0625/tz/branch/main/graph/badge.svg)](https://codecov.io/gh/min0625/tz)

[English](./README.md) | **繁體中文**

為 Go 提供 `TimeZone` 型別的小型函式庫，以 IANA 時區資料庫為基礎。

## 特色

- **零值即 UTC** — `TimeZone{}` 代表 UTC。載入 `"UTC"` 或空字串必定得到零值。
- **IANA 名稱** — 接受任何 [IANA 時區資料庫](https://www.iana.org/time-zones) 名稱（例如 `"America/New_York"`）。`time.LoadLocation` 可能接受的路徑寫法（例如 `"./UTC"`）則會[被拒絕](#可接受的名稱)。
- **不支援 `"Local"`** — `"Local"` 和 `"localtime"` 在不同機器上代表不同時區，一律以錯誤拒絕。
- **相等判斷** — 請使用 `Equal` 方法進行比較；由於 `TimeZone` 內含 `*time.Location` 指標，`==` 僅適用於與零值比較。
- **豐富的介面支援** — 實作 `fmt.Stringer`、`sql.Scanner`、`driver.Valuer`、`encoding.TextAppender`、`encoding.TextMarshaler/Unmarshaler`、`encoding.BinaryMarshaler/Unmarshaler` 及 `json.Marshaler/Unmarshaler`。如果套件不使用這些介面，可能會遺失時區而不回報錯誤，請改存 `z.String()`。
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

### 可接受的名稱

只要 `time.LoadLocation` 能載入，名稱就會被接受，但以下寫法除外，會回傳錯誤：

- `"Local"` 和 `"localtime"`，不分大小寫
- 路徑寫法，例如 `"./localtime"` 或 `"Etc//UTC"`

這不是對照 IANA 資料庫的完整檢查。用來驗證使用者輸入時，請注意：

- 有些系統會多安裝一些不是 IANA 名稱、但也能載入的檔案，例如 `"posixrules"`。換到另一台機器可能無法載入。
- 空字串會被當成 UTC。如果時區是必填，請先自行檢查是否為空字串。
- 把 JSON 解碼到新的 struct 時，缺少欄位、`null` 和 `""` 都會得到 UTC，而且不會回傳錯誤。如果欄位型別是 `*tz.TimeZone`，前兩種情況會是 `nil`，可以和 UTC 區分。如果三種都要拒絕，請先解碼成 `string`，確認不是空字串後再呼叫 `LoadTimeZone`。
- 大小寫是否必須相符，取決於時區資料從哪裡讀取。在不分大小寫的檔案系統上（例如 macOS 預設），`"utc"` 和 `"asia/taipei"` 可以載入；在其他環境（例如 Linux）則會回傳錯誤。載入後會保留這個拼法，所以 `"utc"` 不是零值，而且換到另一台機器可能無法載入。
- 有些 IANA 名稱容易誤解，例如 `"Etc/GMT+8"` 其實比 UTC **慢** 8 小時。

### map key 與別名

- 從同一個名稱載入兩次的 `TimeZone` 不會 `==`，當 map key 會變成不同的鍵。請改用 `z.String()` 當 key。
- `Equal` 比對的是載入時的名稱，所以別名不相等，例如 `"Etc/UTC"` 和 `"UTC"`、`"Asia/Calcutta"` 和 `"Asia/Kolkata"`。

### 被省略的欄位

UTC 是零值，所以 JSON 的 `omitzero`，以及 `gopkg.in/yaml.v3` 等 YAML 套件的 `omitempty`，都會省略它：

- `tz.TimeZone` 欄位不會遺失資料：解碼到新的 struct 時會再得到 UTC。
- 指向 UTC 的 `*tz.TimeZone` 欄位也會被省略，解碼後會變成 `nil`。如果需要區分 UTC 和 `nil`，JSON 請改用只省略 `nil` 的 `omitempty`，YAML 則不要使用 `omitempty`。
- 有些資料庫套件也會把零值當成「沒有填」，可能把 UTC 存成 `NULL` 或欄位的預設值。`github.com/uptrace/bun` 在使用某些選項（例如 `nullzero`）時會這樣；`github.com/go-pg/pg` 則是每個欄位都會，除非加上 `use_zero`，例如 `pg:"zone,use_zero"`。使用前請先確認套件的行為。

### 允許 NULL 的欄位

和 `int`、`string` 一樣，把 `NULL` 讀進 `TimeZone` 會回傳錯誤。如果欄位允許 `NULL`，請把變數或 struct 欄位改成以下其中一種型別：

- `*tz.TimeZone` — `NULL` 會變成 `nil`。
- `sql.Null[tz.TimeZone]` — `NULL` 時 `Valid` 為 `false`。使用 `V` 之前請先檢查 `Valid`，因為 `NULL` 時 `V` 是 UTC。

```go
var z *tz.TimeZone // 欄位為 NULL 時是 nil
err := row.Scan(&z)
```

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
