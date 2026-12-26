// Package tz provides a TimeZone type based on IANA time zone database names.
package tz

import (
	"database/sql"
	"database/sql/driver"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"
)

// TimeZone represents an IANA time zone based on the time.LoadLocation format.
// Valid values are "UTC" or an IANA time zone database name (e.g. "America/New_York").
// See: https://www.iana.org/time-zones.
//
// Names are resolved by time.LoadLocation, with two exceptions that are
// rejected: "Local" and "localtime" in any letter case, which mean the time
// zone of the machine, and path spellings such as "./localtime" or "Etc//UTC".
// This is not a full check against the IANA database.
//
// The zero value represents the UTC time zone. Loading "UTC" or an empty
// string results in the zero value. Other names for UTC, such as "Etc/UTC",
// load as non-zero values that are not equal to UTCTimeZone.
//
// Whether a name in a different letter case, such as "utc", is accepted
// depends on the platform: a case-insensitive file system (e.g. the macOS
// default) accepts it. Such a name loads as a non-zero value that keeps the
// spelling as given.
//
// To compare two TimeZone values, use the [TimeZone.Equal] method rather than
// the == operator. A TimeZone holds a *time.Location, and time.LoadLocation
// returns a distinct pointer on each call, so two values loaded from the same
// name are not guaranteed to be ==. (Comparing against the zero value with
// == is safe, since the zero value holds a nil pointer.) For the same reason,
// do not use TimeZone as a map key; key by [TimeZone.String] instead.
//
//nolint:recvcheck // Scan, LoadString and Unmarshal* must mutate; other methods stay value receivers so the zero value is UTC.
type TimeZone struct {
	loc *time.Location
}

// UTCTimeZone is the zero value TimeZone representing the UTC time zone.
//
// Do not use &UTCTimeZone as a *TimeZone value: Scan or decoding writes
// through the pointer and changes this variable for the whole program. Use
// &TimeZone{} instead.
var UTCTimeZone = TimeZone{}

var (
	_ fmt.Stringer               = TimeZone{}
	_ sql.Scanner                = &TimeZone{}
	_ driver.Valuer              = TimeZone{}
	_ encoding.TextAppender      = TimeZone{}
	_ encoding.TextMarshaler     = TimeZone{}
	_ encoding.TextUnmarshaler   = &TimeZone{}
	_ encoding.BinaryMarshaler   = TimeZone{}
	_ encoding.BinaryUnmarshaler = &TimeZone{}
	_ json.Marshaler             = TimeZone{}
	_ json.Unmarshaler           = &TimeZone{}
	_ interface{ IsZero() bool } = TimeZone{} // no exported interface in the standard library
)

// LoadTimeZone loads a TimeZone by IANA time zone name.
// As with time.LoadLocation, an empty string and "UTC" both mean UTC; they
// return the zero value.
// Returns an error if the name cannot be loaded or is one of the spellings
// that [TimeZone] rejects, such as "Local".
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

// IsZero reports whether z is the zero value, which is UTC. It is the same as
// z == TimeZone{}. True does not mean that the time zone is missing.
//
// Encoders call it to decide what to omit. Without it, the omitempty option of
// some of them, such as gopkg.in/yaml.v3, omits every TimeZone, because they
// do not look at unexported fields.
//
// Encoders also call it through a pointer: the omitzero option of
// encoding/json omits a *TimeZone that points to UTC, not only a nil one.
func (z TimeZone) IsZero() bool {
	return z.loc == nil
}

// LoadString loads a TimeZone by IANA time zone name.
// As with time.LoadLocation, an empty string and "UTC" both mean UTC; they
// set z to the zero value.
// Returns an error if the name cannot be loaded or is one of the spellings
// that [TimeZone] rejects, such as "Local".
// On error z is not modified.
func (z *TimeZone) LoadString(s string) error {
	// An empty string means UTC, as with time.LoadLocation. It is not an IANA
	// name, so handle it before the name checks.
	if s == "" {
		*z = TimeZone{}

		return nil
	}

	// time.LoadLocation uses the name as a file path, so "./localtime" would
	// get past isLocalName. Every IANA name is already a clean path.
	if isLocalName(s) || path.Clean(s) != s {
		// The name may be untrusted input: quote it, so that a line break in it
		// cannot forge a log line, and cut it, so that it cannot flood a log.
		return fmt.Errorf("invalid TimeZone: %.64q", s)
	}

	loc, err := time.LoadLocation(s)
	if err != nil {
		// Do not return err itself: its text can contain the name as given.
		return fmt.Errorf("invalid TimeZone: %.64q", s)
	}

	// time.LoadLocation returns time.UTC for "UTC"; UTC is the zero value.
	if loc == time.UTC {
		loc = nil
	}

	z.loc = loc

	return nil
}

// isLocalName reports whether s names the time zone of the machine, which
// differs between machines.
func isLocalName(s string) bool {
	// Match "Local" by name. Do not compare the loaded location with
	// time.Local instead: a program may set time.Local = time.UTC, which would
	// misclassify "UTC" as "Local".
	//
	// Ignore case: a case-insensitive file system (e.g. the macOS default)
	// finds the "localtime" file in any letter case.
	return strings.EqualFold(s, "Local") || strings.EqualFold(s, "localtime")
}

// String returns the IANA time zone name, or "UTC" for the zero value.
// It implements the fmt.Stringer interface.
func (z TimeZone) String() string {
	return z.Location().String()
}

// Scan implements the sql.Scanner interface.
// It accepts a string or []byte value containing an IANA time zone name.
// An empty string means UTC, as with [TimeZone.LoadString].
// NULL values are not supported and will return an error.
// To read a column that allows NULL, use a variable of type *TimeZone or
// [sql.Null] instead.
// On error z is not modified.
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
// Empty text means UTC, as with [TimeZone.LoadString].
// On error z is not modified.
func (z *TimeZone) UnmarshalText(text []byte) error {
	return z.LoadString(string(text))
}

// MarshalBinary implements the encoding.BinaryMarshaler interface.
// The binary form is the same as the text form: the IANA name.
func (z TimeZone) MarshalBinary() (data []byte, err error) {
	return z.MarshalText()
}

// UnmarshalBinary implements the encoding.BinaryUnmarshaler interface.
// It accepts the same input as [TimeZone.UnmarshalText].
// On error z is not modified.
func (z *TimeZone) UnmarshalBinary(data []byte) error {
	return z.UnmarshalText(data)
}

// MarshalJSON implements the json.Marshaler interface.
// It encodes the time zone as a JSON string containing the IANA name.
func (z TimeZone) MarshalJSON() ([]byte, error) {
	return json.Marshal(z.String())
}

// UnmarshalJSON implements the json.Unmarshaler interface.
// It decodes an IANA time zone name from a JSON string.
// An empty string means UTC, as with [TimeZone.LoadString].
// A JSON null value is ignored and leaves the receiver unchanged.
// On error z is not modified.
func (z *TimeZone) UnmarshalJSON(data []byte) error {
	// Ignore null, like in the main JSON package.
	// See: https://pkg.go.dev/encoding/json#Unmarshal.
	if string(data) == "null" {
		return nil
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	return z.LoadString(s)
}
