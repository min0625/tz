// Package tz provides a TimeZone type based on IANA time zone database names.
package tz

import (
	"database/sql"
	"database/sql/driver"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// TimeZone represents an IANA time zone based on the time.LoadLocation format.
// The "Local" time zone is not supported.
// Valid values are "UTC" or an IANA time zone database name (e.g. "America/New_York").
// See: https://www.iana.org/time-zones.
// The zero value represents the UTC time zone.
// Names are resolved by time.LoadLocation. The names for which it returns
// time.UTC, "UTC" and an empty string, result in the zero value. Other names
// for UTC, such as "Etc/UTC", load as non-zero values that are not equal to
// UTCTimeZone.
//
// To compare two TimeZone values, use the [TimeZone.Equal] method rather than
// the == operator. A TimeZone holds a *time.Location, and time.LoadLocation
// returns a distinct pointer on each call, so two values loaded from the same
// name are not guaranteed to be ==. (Comparing against the zero value with
// == is safe, since the zero value holds a nil pointer.) For the same reason,
// do not use TimeZone as a map key; key by [TimeZone.String] instead.
type TimeZone struct {
	loc *time.Location
}

// UTCTimeZone is the zero value TimeZone representing the UTC time zone.
var UTCTimeZone = TimeZone{}

var (
	_ fmt.Stringer             = TimeZone{}
	_ sql.Scanner              = &TimeZone{}
	_ driver.Valuer            = TimeZone{}
	_ encoding.TextAppender    = TimeZone{}
	_ encoding.TextMarshaler   = TimeZone{}
	_ encoding.TextUnmarshaler = &TimeZone{}
	_ json.Marshaler           = TimeZone{}
	_ json.Unmarshaler         = &TimeZone{}
)

// LoadTimeZone loads a TimeZone by IANA time zone name.
// As with time.LoadLocation, an empty string and "UTC" both mean UTC; they
// return the zero value.
// Returns an error if the name is invalid or equals "Local".
func LoadTimeZone(name string) (TimeZone, error) {
	var z TimeZone
	if err := z.LoadString(name); err != nil {
		return TimeZone{}, err
	}

	return z, nil
}

// MustLoadTimeZone is like [LoadTimeZone] but panics if the name is invalid.
// It is intended for use in variable initializations and tests where the
// time zone name is known to be valid.
func MustLoadTimeZone(name string) TimeZone {
	z, err := LoadTimeZone(name)
	if err != nil {
		panic(err)
	}

	return z
}

// Location returns the *time.Location for this TimeZone.
// The zero value (UTC) returns time.UTC; it never returns nil.
func (z TimeZone) Location() *time.Location {
	if loc := z.loc; loc != nil {
		return loc
	}

	return time.UTC
}

// Equal reports whether z and other represent the same IANA time zone.
//
// Use Equal instead of the == operator: a TimeZone holds a *time.Location,
// and time.LoadLocation returns a distinct pointer on each call, so two
// TimeZone values loaded from the same name are not guaranteed to be ==.
//
// Equal compares names as loaded and does not resolve aliases: "Etc/UTC" is
// not equal to "UTC", and "Asia/Calcutta" is not equal to "Asia/Kolkata".
func (z TimeZone) Equal(other TimeZone) bool {
	return z.String() == other.String()
}

// LoadString loads a TimeZone by IANA time zone name.
// As with time.LoadLocation, an empty string and "UTC" both mean UTC; they
// set z to the zero value.
// Returns an error if the name is invalid or equals "Local".
// On error z is not modified.
func (z *TimeZone) LoadString(s string) error {
	// Reject "Local" by name before loading: time.LoadLocation("Local")
	// returns time.Local, which differs between machines. Do not compare the
	// loaded location with time.Local instead: a program may set
	// time.Local = time.UTC, which would misclassify "UTC" as "Local".
	if s == "Local" {
		return errors.New("invalid TimeZone: Local")
	}

	loc, err := time.LoadLocation(s)
	if err != nil {
		return err
	}

	// time.LoadLocation returns time.UTC for "" and "UTC"; UTC is the zero
	// value.
	if loc == time.UTC {
		loc = nil
	}

	z.loc = loc

	return nil
}

// String returns the IANA time zone name, or "UTC" for the zero value.
// It implements the fmt.Stringer interface.
func (z TimeZone) String() string {
	return z.Location().String()
}

// Scan implements the sql.Scanner interface.
// It accepts a string or []byte value containing an IANA time zone name.
// NULL values are not supported and will return an error.
func (z *TimeZone) Scan(value any) error {
	var ns sql.NullString
	if err := ns.Scan(value); err != nil {
		return err
	}

	if !ns.Valid {
		return errors.New("converting NULL to TimeZone is unsupported")
	}

	return z.LoadString(ns.String)
}

// Value implements the driver.Valuer interface.
// It always returns the IANA time zone name as a string driver.Value.
func (z TimeZone) Value() (driver.Value, error) {
	return z.String(), nil
}

// AppendText implements the encoding.TextAppender interface.
// It appends the IANA time zone name (e.g. "America/New_York" or "UTC") to b
// and returns the extended buffer.
func (z TimeZone) AppendText(b []byte) ([]byte, error) {
	return append(b, z.String()...), nil
}

// MarshalText implements the encoding.TextMarshaler interface.
// It encodes the time zone as its IANA name (e.g. "America/New_York" or "UTC").
func (z TimeZone) MarshalText() (text []byte, err error) {
	return z.AppendText(nil)
}

// UnmarshalText implements the encoding.TextUnmarshaler interface.
// It decodes an IANA time zone name from text.
func (z *TimeZone) UnmarshalText(text []byte) error {
	return z.LoadString(string(text))
}

// MarshalJSON implements the json.Marshaler interface.
// It encodes the time zone as a JSON string containing the IANA name.
func (z TimeZone) MarshalJSON() ([]byte, error) {
	return json.Marshal(z.String())
}

// UnmarshalJSON implements the json.Unmarshaler interface.
// It decodes an IANA time zone name from a JSON string.
// A JSON null value is ignored and leaves the receiver unchanged.
func (z *TimeZone) UnmarshalJSON(data []byte) error {
	// Ignore null, like in the main JSON package.
	// See: https://pkg.go.dev/encoding/json#Unmarshaler.
	if string(data) == "null" {
		return nil
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	return z.LoadString(s)
}
