package tz_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/min0625/tz"
)

func ExampleTimeZone() {
	z, err := tz.LoadTimeZone("America/New_York")
	if err != nil {
		panic(err)
	}

	fmt.Println(z)

	// Output:
	// America/New_York
}

func ExampleTimeZone_zeroValue() {
	// Loading "UTC" (or an empty string) always yields the zero value.
	z, err := tz.LoadTimeZone("UTC")
	if err != nil {
		panic(err)
	}

	fmt.Println(z == tz.TimeZone{})

	// Output:
	// true
}

func ExampleTimeZone_Location() {
	t := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	z := tz.MustLoadTimeZone("America/New_York")
	fmt.Println(t.In(z.Location()))

	// The zero value is UTC.
	fmt.Println(t.In(tz.TimeZone{}.Location()))

	// Output:
	// 2025-12-31 19:00:00 -0500 EST
	// 2026-01-01 00:00:00 +0000 UTC
}

func ExampleTimeZone_Equal() {
	a := tz.MustLoadTimeZone("America/New_York")
	b := tz.MustLoadTimeZone("America/New_York")

	// Each load returns a distinct *time.Location, so == is unreliable,
	// but Equal compares by IANA name.
	fmt.Println(a == b)
	fmt.Println(a.Equal(b))

	// The zero value equals "UTC".
	fmt.Println(tz.TimeZone{}.Equal(tz.MustLoadTimeZone("UTC")))

	// Output:
	// false
	// true
	// true
}

func ExampleTimeZone_IsZero_pointer() {
	type Event struct {
		A *tz.TimeZone `json:"a,omitzero"`
		B *tz.TimeZone `json:"b,omitempty"`
	}

	utc := tz.MustLoadTimeZone("UTC")

	// omitzero calls IsZero, so it omits a pointer to UTC. omitempty omits
	// only a nil pointer.
	data, err := json.Marshal(Event{A: &utc, B: &utc})
	if err != nil {
		panic(err)
	}

	fmt.Println(string(data))

	// Output:
	// {"b":"UTC"}
}

func ExampleLoadTimeZone_errors() {
	// "Local" is always rejected.
	_, err := tz.LoadTimeZone("Local")
	fmt.Println(err)

	// So is a path spelling of a name.
	_, err = tz.LoadTimeZone("./UTC")
	fmt.Println(err)

	// An unknown name is rejected too.
	_, err = tz.LoadTimeZone("Not/A_Zone")
	fmt.Println(err)

	// Output:
	// invalid TimeZone: "Local"
	// invalid TimeZone: "./UTC"
	// invalid TimeZone: "Not/A_Zone"
}

func ExampleMustLoadTimeZone() {
	z := tz.MustLoadTimeZone("America/New_York")
	fmt.Println(z.String())

	// Output:
	// America/New_York
}

func ExampleTimeZone_LoadString() {
	var z tz.TimeZone
	if err := z.LoadString("Asia/Tokyo"); err != nil {
		panic(err)
	}

	fmt.Println(z)

	// Loading "UTC" (or an empty string) resets z to the zero value.
	if err := z.LoadString("UTC"); err != nil {
		panic(err)
	}

	fmt.Println(z == tz.TimeZone{})

	// Output:
	// Asia/Tokyo
	// true
}

func ExampleTimeZone_Scan() {
	var z tz.TimeZone
	if err := z.Scan("America/New_York"); err != nil {
		panic(err)
	}

	fmt.Println(z)

	// Output:
	// America/New_York
}

func ExampleTimeZone_Scan_null() {
	// Scanning NULL into a TimeZone is an error.
	var z tz.TimeZone

	fmt.Println(z.Scan(nil))

	// If the column allows NULL, use sql.Null (or *tz.TimeZone) instead.
	var n sql.Null[tz.TimeZone]
	if err := n.Scan(nil); err != nil {
		panic(err)
	}

	fmt.Println(n.Valid)

	// Output:
	// converting NULL to TimeZone is unsupported
	// false
}

func ExampleTimeZone_Value() {
	z, err := tz.LoadTimeZone("America/New_York")
	if err != nil {
		panic(err)
	}

	v, err := z.Value()
	fmt.Printf("%v %T %v\n", v, v, err)

	// Output:
	// America/New_York string <nil>
}

func ExampleTimeZone_Value_zeroValue() {
	var z tz.TimeZone

	// The zero value is stored as the "UTC" string, never as NULL.
	v, err := z.Value()
	fmt.Printf("%v %T %v\n", v, v, err)

	// Output:
	// UTC string <nil>
}

func ExampleUTCTimeZone() {
	z := tz.MustLoadTimeZone("UTC")
	fmt.Println(z == tz.UTCTimeZone)

	// Output:
	// true
}

func ExampleTimeZone_AppendText() {
	z := tz.MustLoadTimeZone("Asia/Tokyo")

	b, err := z.AppendText([]byte("zone="))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(b))

	// Output:
	// zone=Asia/Tokyo
}

func ExampleTimeZone_MarshalText() {
	z := tz.MustLoadTimeZone("Asia/Tokyo")

	text, err := z.MarshalText()
	if err != nil {
		panic(err)
	}

	fmt.Println(string(text))

	// Output:
	// Asia/Tokyo
}

func ExampleTimeZone_UnmarshalText() {
	var z tz.TimeZone
	if err := z.UnmarshalText([]byte("Asia/Tokyo")); err != nil {
		panic(err)
	}

	fmt.Println(z)

	// Output:
	// Asia/Tokyo
}

func ExampleTimeZone_MarshalBinary() {
	z := tz.MustLoadTimeZone("Asia/Tokyo")

	data, err := z.MarshalBinary()
	if err != nil {
		panic(err)
	}

	fmt.Printf("%q\n", data)

	// Output:
	// "Asia/Tokyo"
}

func ExampleTimeZone_UnmarshalBinary() {
	var z tz.TimeZone
	if err := z.UnmarshalBinary([]byte("Asia/Tokyo")); err != nil {
		panic(err)
	}

	fmt.Println(z)

	// Output:
	// Asia/Tokyo
}

func ExampleTimeZone_MarshalJSON() {
	type Event struct {
		Name     string      `json:"name"`
		TimeZone tz.TimeZone `json:"time_zone"`
	}

	e := Event{
		Name:     "Meeting",
		TimeZone: tz.MustLoadTimeZone("Europe/London"),
	}

	data, err := json.Marshal(e)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(data))

	// Output:
	// {"name":"Meeting","time_zone":"Europe/London"}
}

func ExampleTimeZone_MarshalJSON_omitzero() {
	type Event struct {
		Name string `json:"name"`
		// UTC is the zero value, so omitzero omits it. omitempty does not.
		TimeZone tz.TimeZone `json:"time_zone,omitzero"`
	}

	e := Event{
		Name:     "Meeting",
		TimeZone: tz.MustLoadTimeZone("UTC"),
	}

	data, err := json.Marshal(e)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(data))

	// Output:
	// {"name":"Meeting"}
}

func ExampleTimeZone_UnmarshalJSON() {
	type Event struct {
		Name     string      `json:"name"`
		TimeZone tz.TimeZone `json:"time_zone"`
	}

	data := []byte(`{"name":"Meeting","time_zone":"Europe/London"}`)

	var e Event
	if err := json.Unmarshal(data, &e); err != nil {
		panic(err)
	}

	fmt.Println(e.Name, e.TimeZone)

	// Output:
	// Meeting Europe/London
}
