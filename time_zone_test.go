package tz_test

import (
	"bytes"
	"database/sql/driver"
	"encoding/gob"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/min0625/tz"
)

// TestMain points ZONEINFO at a temporary directory with two files, so that
// time.LoadLocation accepts their names on every platform. Neither is an IANA
// name:
//
//   - "Localtime": many systems install a "localtime" file that holds the time
//     zone of the machine. The mixed-case name makes sure the code matches any
//     case, not only lowercase.
//   - "utc": a case-insensitive file system (e.g. the macOS default) finds the
//     "UTC" file under this name.
//
// Other names are not in the directory and still load from the usual sources.
//
// The files are written here instead of kept in testdata because the time
// package reads them through syscall, which the go test result cache does not
// track.
//
// This must happen here, before any time zone is loaded: the time package
// reads ZONEINFO only once per process.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "zoneinfo")
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			panic(err)
		}
	}()

	// The smallest valid TZif file (RFC 9636): UTC, with no transitions.
	data := "TZif" + strings.Repeat("\x00", 32) + // version 1, reserved bytes, four zero counts
		"\x00\x00\x00\x01" + // number of zone types
		"\x00\x00\x00\x04" + // length of the names
		"\x00\x00\x00\x00\x00\x00" + // zone type: offset 0, not DST, name at index 0
		"UTC\x00"

	for _, name := range []string{"Localtime", "utc"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			panic(err)
		}
	}

	if err := os.Setenv("ZONEINFO", dir); err != nil {
		panic(err)
	}

	m.Run()
}

func requireNoError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireError(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func requireEqualError(t *testing.T, err error, want string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected error %q, got nil", want)
	}

	if err.Error() != want {
		t.Fatalf("error = %q, want %q", err.Error(), want)
	}
}

// assertEqual compares with reflect.DeepEqual, as testify's assert.Equal did,
// so two TimeZone values match when their locations hold the same data, even
// at distinct pointers.
func assertEqual[T any](t *testing.T, want, got T) {
	t.Helper()

	if !reflect.DeepEqual(want, got) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// assertEqualBytes compares with bytes.Equal, as testify's assert.Equal did
// for []byte, so nil and empty slices match.
func assertEqualBytes(t *testing.T, want, got []byte) {
	t.Helper()

	if !bytes.Equal(want, got) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func assertPanics(t *testing.T, f func()) {
	t.Helper()

	defer func() {
		t.Helper()

		if recover() == nil {
			t.Error("expected a panic")
		}
	}()

	f()
}

func mustLoadTimeZone(t *testing.T, name string) tz.TimeZone {
	t.Helper()

	z, err := tz.LoadTimeZone(name)
	requireNoError(t, err)

	return z
}

func TestLoadTimeZone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		testName string
		name     string
		want     tz.TimeZone
		wantErr  bool
	}{
		{
			testName: "Empty",
			name:     "",
			want:     tz.TimeZone{},
			wantErr:  false,
		},
		{
			testName: "UTC",
			name:     "UTC",
			want:     tz.TimeZone{},
			wantErr:  false,
		},
		{
			testName: "Local",
			name:     "Local",
			want:     tz.TimeZone{},
			wantErr:  true,
		},
		{
			testName: "America/New_York",
			name:     "America/New_York",
			want:     mustLoadTimeZone(t, "America/New_York"),
			wantErr:  false,
		},
		{
			testName: "InvalidName",
			name:     "Invalid/Zone",
			want:     tz.TimeZone{},
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			t.Parallel()

			got, err := tz.LoadTimeZone(tt.name)
			if tt.wantErr {
				requireError(t, err)
			} else {
				requireNoError(t, err)
			}

			assertEqual(t, tt.want, got)
		})
	}
}

func TestMustLoadTimeZone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		testName  string
		name      string
		want      tz.TimeZone
		wantPanic bool
	}{
		{
			testName:  "Empty",
			name:      "",
			want:      tz.TimeZone{},
			wantPanic: false,
		},
		{
			testName:  "UTC",
			name:      "UTC",
			want:      tz.TimeZone{},
			wantPanic: false,
		},
		{
			testName:  "America/New_York",
			name:      "America/New_York",
			want:      mustLoadTimeZone(t, "America/New_York"),
			wantPanic: false,
		},
		{
			testName:  "Local",
			name:      "Local",
			wantPanic: true,
		},
		{
			testName:  "InvalidName",
			name:      "Invalid/Zone",
			wantPanic: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			t.Parallel()

			if tt.wantPanic {
				assertPanics(t, func() {
					tz.MustLoadTimeZone(tt.name)
				})

				return
			}

			assertEqual(t, tt.want, tz.MustLoadTimeZone(tt.name))
		})
	}
}

// TestTimeZone_LocalSetToUTC covers programs that pin the process to UTC with
// time.Local = time.UTC, which makes time.Local and time.UTC the same pointer.
//
// It deliberately does not call t.Parallel: it mutates the global time.Local.
// Sequential top-level tests finish before paused parallel tests resume, so no
// other test observes the mutation.
func TestTimeZone_LocalSetToUTC(t *testing.T) {
	orig := time.Local
	time.Local = time.UTC

	t.Cleanup(func() { time.Local = orig })

	tests := []struct {
		testName string
		load     func(z *tz.TimeZone) error
		want     tz.TimeZone
		wantErr  bool
	}{
		{
			testName: "LoadString/Empty",
			load:     func(z *tz.TimeZone) error { return z.LoadString("") },
			want:     tz.TimeZone{},
			wantErr:  false,
		},
		{
			testName: "LoadString/UTC",
			load:     func(z *tz.TimeZone) error { return z.LoadString("UTC") },
			want:     tz.TimeZone{},
			wantErr:  false,
		},
		{
			testName: "LoadString/Local",
			load:     func(z *tz.TimeZone) error { return z.LoadString("Local") },
			want:     tz.TimeZone{},
			wantErr:  true,
		},
		{
			testName: "LoadString/America/New_York",
			load:     func(z *tz.TimeZone) error { return z.LoadString("America/New_York") },
			want:     mustLoadTimeZone(t, "America/New_York"),
			wantErr:  false,
		},
		{
			testName: "UnmarshalJSON/UTC",
			load:     func(z *tz.TimeZone) error { return z.UnmarshalJSON([]byte(`"UTC"`)) },
			want:     tz.TimeZone{},
			wantErr:  false,
		},
		{
			testName: "Scan/UTC",
			load:     func(z *tz.TimeZone) error { return z.Scan("UTC") },
			want:     tz.TimeZone{},
			wantErr:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			var got tz.TimeZone

			err := tt.load(&got)
			if tt.wantErr {
				requireError(t, err)
			} else {
				requireNoError(t, err)
			}

			assertEqual(t, tt.want, got)
		})
	}
}

// TestTimeZone_LoadString_RejectsLocaltime covers "localtime" and the path
// spellings that could hide it. TestMain's fixture makes time.LoadLocation
// accept all of them on every platform, so only LoadString itself can reject
// them.
func TestTimeZone_LoadString_RejectsLocaltime(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		"Localtime",
		"./Localtime",
		".//Localtime",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := time.LoadLocation(name); err != nil {
				t.Fatalf("the fixture must make time.LoadLocation accept the name: %v", err)
			}

			z := mustLoadTimeZone(t, "Asia/Tokyo")
			requireError(t, z.LoadString(name))
			assertEqual(t, mustLoadTimeZone(t, "Asia/Tokyo"), z)
		})
	}
}

// TestTimeZone_LoadString_LowercaseUTC covers platforms where time.LoadLocation
// accepts "utc", which TestMain's fixture makes true everywhere. It must keep
// its spelling and not become the zero value, whose name is "UTC".
func TestTimeZone_LoadString_LowercaseUTC(t *testing.T) {
	t.Parallel()

	assertEqual(t, "utc", mustLoadTimeZone(t, "utc").String())
}

// TestTimeZone_LoadString_InvalidNameError checks the error text for names
// that LoadString itself rejects and for names that time.LoadLocation rejects.
// Both must quote the name, so that a line break in it cannot forge a log
// line, and shorten it, so that a huge name cannot flood a log.
func TestTimeZone_LoadString_InvalidNameError(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("a", 1000)
	wantLong := `invalid TimeZone: "` + long[:64] + `"`

	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "PathWithLineBreak",
			s:    "./UTC \n",
			want: `invalid TimeZone: "./UTC \n"`,
		},
		{
			name: "UnknownWithLineBreak",
			s:    "foo\nINFO forged line",
			want: `invalid TimeZone: "foo\nINFO forged line"`,
		},
		{
			name: "PathLong",
			s:    long + "/",
			want: wantLong,
		},
		{
			name: "UnknownLong",
			s:    long,
			want: wantLong,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var z tz.TimeZone
			requireEqualError(t, z.LoadString(tt.s), tt.want)
		})
	}
}

func TestTimeZone_Location_ZeroValueReturnUTC(t *testing.T) {
	t.Parallel()

	if (tz.TimeZone{}).Location() != time.UTC {
		t.Error("Location() must return the time.UTC pointer")
	}
}

func TestTimeZone_Location_NonUTC(t *testing.T) {
	t.Parallel()

	z := mustLoadTimeZone(t, "America/New_York")
	loc := z.Location()

	assertEqual(t, "America/New_York", loc.String())

	if loc == time.UTC {
		t.Error("Location() must not return the time.UTC pointer")
	}
}

func TestTimeZone_Equal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		z    tz.TimeZone
		o    tz.TimeZone
		want bool
	}{
		{
			name: "BothZeroValue",
			z:    tz.TimeZone{},
			o:    tz.TimeZone{},
			want: true,
		},
		{
			name: "ZeroValueAndUTC",
			z:    tz.TimeZone{},
			o:    mustLoadTimeZone(t, "UTC"),
			want: true,
		},
		{
			name: "SameNameDistinctPointers",
			z:    mustLoadTimeZone(t, "America/New_York"),
			o:    mustLoadTimeZone(t, "America/New_York"),
			want: true,
		},
		{
			name: "Different",
			z:    mustLoadTimeZone(t, "America/New_York"),
			o:    mustLoadTimeZone(t, "Asia/Tokyo"),
			want: false,
		},
		{
			name: "NonUTCAndZeroValue",
			z:    mustLoadTimeZone(t, "Asia/Tokyo"),
			o:    tz.TimeZone{},
			want: false,
		},
		{
			name: "AliasOfUTC",
			z:    mustLoadTimeZone(t, "Etc/UTC"),
			o:    tz.TimeZone{},
			want: false,
		},
		{
			name: "Alias",
			z:    mustLoadTimeZone(t, "Asia/Calcutta"),
			o:    mustLoadTimeZone(t, "Asia/Kolkata"),
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assertEqual(t, tt.want, tt.z.Equal(tt.o))
			assertEqual(t, tt.want, tt.o.Equal(tt.z))
		})
	}
}

func TestTimeZone_IsZero(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		z    tz.TimeZone
		want bool
	}{
		{
			name: "ZeroValue",
			z:    tz.TimeZone{},
			want: true,
		},
		{
			name: "UTC",
			z:    mustLoadTimeZone(t, "UTC"),
			want: true,
		},
		{
			name: "AliasOfUTC",
			z:    mustLoadTimeZone(t, "Etc/UTC"),
			want: false,
		},
		{
			name: "America/New_York",
			z:    mustLoadTimeZone(t, "America/New_York"),
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assertEqual(t, tt.want, tt.z.IsZero())
		})
	}
}

func TestTimeZone_LoadString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		giveTimeZone tz.TimeZone
		data         string
		wantTimeZone tz.TimeZone
		wantErr      bool
	}{
		{
			name:         "Empty",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         "",
			wantTimeZone: tz.TimeZone{},
			wantErr:      false,
		},
		{
			name:         "UTC",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         "UTC",
			wantTimeZone: mustLoadTimeZone(t, "UTC"),
			wantErr:      false,
		},
		{
			name:         "America/New_York",
			data:         "America/New_York",
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      false,
		},
		{
			name:         "Asia/Tokyo",
			data:         "Asia/Tokyo",
			wantTimeZone: mustLoadTimeZone(t, "Asia/Tokyo"),
			wantErr:      false,
		},
		{
			name:         "ErrName",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         "ErrName",
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
		{
			name:         "Local",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         "Local",
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
		{
			name:         "localtime",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         "localtime",
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
		{
			name:         "PathSpelling",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         "Etc//UTC",
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
		{
			name:         "Etc/GMT+8",
			data:         "Etc/GMT+8",
			wantTimeZone: mustLoadTimeZone(t, "Etc/GMT+8"),
			wantErr:      false,
		},
		{
			name:         "America/Argentina/Buenos_Aires",
			data:         "America/Argentina/Buenos_Aires",
			wantTimeZone: mustLoadTimeZone(t, "America/Argentina/Buenos_Aires"),
			wantErr:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			z := tt.giveTimeZone

			err := z.LoadString(tt.data)
			if tt.wantErr {
				requireError(t, err)
			} else {
				requireNoError(t, err)
			}

			assertEqual(t, tt.wantTimeZone, z)
		})
	}
}

func TestTimeZone_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		z    tz.TimeZone
		want string
	}{
		{
			name: "Empty",
			z:    mustLoadTimeZone(t, ""),
			want: "UTC",
		},
		{
			name: "UTC",
			z:    mustLoadTimeZone(t, "UTC"),
			want: "UTC",
		},
		{
			name: "America/New_York",
			z:    mustLoadTimeZone(t, "America/New_York"),
			want: "America/New_York",
		},
		{
			name: "Asia/Tokyo",
			z:    mustLoadTimeZone(t, "Asia/Tokyo"),
			want: "Asia/Tokyo",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertEqual(t, tt.want, tt.z.String())
		})
	}
}

func TestTimeZone_Scan(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		giveTimeZone tz.TimeZone
		value        any
		wantTimeZone tz.TimeZone
		wantErr      bool
	}{
		{
			name:         "string_Empty",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			value:        "",
			wantTimeZone: tz.TimeZone{},
			wantErr:      false,
		},
		{
			name:         "string_UTC",
			value:        "UTC",
			wantTimeZone: mustLoadTimeZone(t, "UTC"),
			wantErr:      false,
		},
		{
			name:         "string_America/New_York",
			value:        "America/New_York",
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      false,
		},
		{
			name:         "string_Asia/Tokyo",
			value:        "Asia/Tokyo",
			wantTimeZone: mustLoadTimeZone(t, "Asia/Tokyo"),
			wantErr:      false,
		},
		{
			name:         "bytes_America/New_York",
			value:        []byte("America/New_York"),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      false,
		},
		{
			name:         "bytes_ErrName",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			value:        []byte("ErrName"),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
		{
			name:         "string_ErrName",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			value:        "ErrName",
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
		{
			name:         "nil",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			value:        nil,
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
		{
			name:         "unsupported_type",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			value:        []int{1},
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			z := tt.giveTimeZone

			err := z.Scan(tt.value)
			if tt.wantErr {
				requireError(t, err)
			} else {
				requireNoError(t, err)
			}

			assertEqual(t, tt.wantTimeZone, z)
		})
	}
}

func TestTimeZone_Value(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		z       tz.TimeZone
		want    driver.Value
		wantErr bool
	}{
		{
			name:    "UTC",
			z:       mustLoadTimeZone(t, "UTC"),
			want:    "UTC",
			wantErr: false,
		},
		{
			name:    "Asia/Tokyo",
			z:       mustLoadTimeZone(t, "Asia/Tokyo"),
			want:    "Asia/Tokyo",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.z.Value()
			if tt.wantErr {
				requireError(t, err)
			} else {
				requireNoError(t, err)
			}

			assertEqual(t, tt.want, got)
		})
	}
}

func TestTimeZone_AppendText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		z       tz.TimeZone
		prefix  []byte
		want    []byte
		wantErr bool
	}{
		{
			name:    "UTC",
			z:       mustLoadTimeZone(t, "UTC"),
			want:    []byte("UTC"),
			wantErr: false,
		},
		{
			name:    "Asia/Tokyo",
			z:       mustLoadTimeZone(t, "Asia/Tokyo"),
			want:    []byte("Asia/Tokyo"),
			wantErr: false,
		},
		{
			name:    "AppendsToExistingBuffer",
			z:       mustLoadTimeZone(t, "Asia/Tokyo"),
			prefix:  []byte("zone="),
			want:    []byte("zone=Asia/Tokyo"),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.z.AppendText(tt.prefix)
			if tt.wantErr {
				requireError(t, err)
			} else {
				requireNoError(t, err)
			}

			assertEqualBytes(t, tt.want, got)
		})
	}
}

func TestTimeZone_MarshalText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		z       tz.TimeZone
		want    []byte
		wantErr bool
	}{
		{
			name:    "UTC",
			z:       mustLoadTimeZone(t, "UTC"),
			want:    []byte("UTC"),
			wantErr: false,
		},
		{
			name:    "Asia/Tokyo",
			z:       mustLoadTimeZone(t, "Asia/Tokyo"),
			want:    []byte("Asia/Tokyo"),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.z.MarshalText()
			if tt.wantErr {
				requireError(t, err)
			} else {
				requireNoError(t, err)
			}

			assertEqualBytes(t, tt.want, got)
		})
	}
}

func TestTimeZone_UnmarshalText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		giveTimeZone tz.TimeZone
		data         []byte
		wantTimeZone tz.TimeZone
		wantErr      bool
	}{
		{
			name:         "UTC",
			data:         []byte("UTC"),
			wantTimeZone: mustLoadTimeZone(t, "UTC"),
			wantErr:      false,
		},
		{
			name:         "America/New_York",
			data:         []byte("America/New_York"),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      false,
		},
		{
			name:         "Asia/Tokyo",
			data:         []byte("Asia/Tokyo"),
			wantTimeZone: mustLoadTimeZone(t, "Asia/Tokyo"),
			wantErr:      false,
		},
		{
			name:         "Empty",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         []byte(""),
			wantTimeZone: tz.TimeZone{},
			wantErr:      false,
		},
		{
			name:         "ErrName",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         []byte("ErrName"),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
		{
			name:         "Local",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         []byte("Local"),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			z := tt.giveTimeZone

			err := z.UnmarshalText(tt.data)
			if tt.wantErr {
				requireError(t, err)
			} else {
				requireNoError(t, err)
			}

			assertEqual(t, tt.wantTimeZone, z)
		})
	}
}

// TestTimeZone_MarshalBinary checks the exact bytes: users store them, so the
// format must not change.
func TestTimeZone_MarshalBinary(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"UTC", "Asia/Tokyo"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := mustLoadTimeZone(t, name).MarshalBinary()
			requireNoError(t, err)
			assertEqualBytes(t, []byte(name), got)
		})
	}
}

// TestTimeZone_UnmarshalBinary checks only the error case: the gob round trip
// covers success, and TestTimeZone_UnmarshalText covers the other inputs.
func TestTimeZone_UnmarshalBinary(t *testing.T) {
	t.Parallel()

	z := mustLoadTimeZone(t, "America/New_York")

	requireError(t, z.UnmarshalBinary([]byte("Local")))
	assertEqual(t, mustLoadTimeZone(t, "America/New_York"), z)
}

func TestTimeZone_MarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		z       tz.TimeZone
		want    []byte
		wantErr bool
	}{
		{
			name:    "UTC",
			z:       mustLoadTimeZone(t, "UTC"),
			want:    []byte(`"UTC"`),
			wantErr: false,
		},
		{
			name:    "Asia/Tokyo",
			z:       mustLoadTimeZone(t, "Asia/Tokyo"),
			want:    []byte(`"Asia/Tokyo"`),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.z.MarshalJSON()
			if tt.wantErr {
				requireError(t, err)
			} else {
				requireNoError(t, err)
			}

			assertEqualBytes(t, tt.want, got)
		})
	}
}

func TestTimeZone_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		giveTimeZone tz.TimeZone
		data         []byte
		wantTimeZone tz.TimeZone
		wantErr      bool
	}{
		{
			name:         "Empty",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         []byte(`""`),
			wantTimeZone: tz.TimeZone{},
			wantErr:      false,
		},
		{
			name:         "UTC",
			data:         []byte(`"UTC"`),
			wantTimeZone: mustLoadTimeZone(t, "UTC"),
			wantErr:      false,
		},
		{
			name:         "America/New_York",
			data:         []byte(`"America/New_York"`),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      false,
		},
		{
			name:         "EscapedSlash",
			data:         []byte(`"America\/New_York"`),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      false,
		},
		{
			name:         "Asia/Tokyo",
			data:         []byte(`"Asia/Tokyo"`),
			wantTimeZone: mustLoadTimeZone(t, "Asia/Tokyo"),
			wantErr:      false,
		},
		{
			name:         "ErrName",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         []byte(`"ErrName"`),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
		{
			name:         "null",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         []byte(`null`),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      false,
		},
		{
			name:         "Local",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         []byte(`"Local"`),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
		{
			name:         "NumberNotString",
			giveTimeZone: mustLoadTimeZone(t, "America/New_York"),
			data:         []byte(`123`),
			wantTimeZone: mustLoadTimeZone(t, "America/New_York"),
			wantErr:      true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			z := tt.giveTimeZone

			err := z.UnmarshalJSON(tt.data)
			if tt.wantErr {
				requireError(t, err)
			} else {
				requireNoError(t, err)
			}

			assertEqual(t, tt.wantTimeZone, z)
		})
	}
}

// TestTimeZone_JSONFieldMarshal checks whole structs: encoding/json decides from
// the field type and the tag what to omit, which calling MarshalJSON cannot show.
func TestTimeZone_JSONFieldMarshal(t *testing.T) {
	t.Parallel()

	type fields struct {
		Value         tz.TimeZone  `json:"value"`
		ValueOmitZero tz.TimeZone  `json:"value_omitzero,omitzero"`
		Ptr           *tz.TimeZone `json:"ptr"`
		PtrOmitEmpty  *tz.TimeZone `json:"ptr_omitempty,omitempty"`
		PtrOmitZero   *tz.TimeZone `json:"ptr_omitzero,omitzero"`
	}

	utc := mustLoadTimeZone(t, "UTC")
	tokyo := mustLoadTimeZone(t, "Asia/Tokyo")

	tests := []struct {
		name string
		give fields
		want string
	}{
		{
			name: "ZeroValue",
			give: fields{},
			want: `{"value":"UTC","ptr":null}`,
		},
		{
			name: "UTC",
			give: fields{utc, utc, &utc, &utc, &utc},
			want: `{"value":"UTC","ptr":"UTC","ptr_omitempty":"UTC"}`,
		},
		{
			name: "Asia/Tokyo",
			give: fields{tokyo, tokyo, &tokyo, &tokyo, &tokyo},
			want: `{"value":"Asia/Tokyo","value_omitzero":"Asia/Tokyo",` +
				`"ptr":"Asia/Tokyo","ptr_omitempty":"Asia/Tokyo","ptr_omitzero":"Asia/Tokyo"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := json.Marshal(tt.give)
			requireNoError(t, err)
			assertEqual(t, tt.want, string(got))
		})
	}
}

func TestTimeZone_JSONRoundTrip(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"", "UTC", "America/New_York", "Asia/Tokyo", "Europe/London"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			original := mustLoadTimeZone(t, name)

			data, err := original.MarshalJSON()
			requireNoError(t, err)

			var decoded tz.TimeZone
			requireNoError(t, decoded.UnmarshalJSON(data))
			assertEqual(t, original, decoded)
		})
	}
}

func TestTimeZone_TextRoundTrip(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"", "UTC", "America/New_York", "Asia/Tokyo", "Europe/London"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			original := mustLoadTimeZone(t, name)

			text, err := original.MarshalText()
			requireNoError(t, err)

			var decoded tz.TimeZone
			requireNoError(t, decoded.UnmarshalText(text))
			assertEqual(t, original, decoded)
		})
	}
}

// TestTimeZone_GobRoundTrip uses a struct field, because encoding/gob rejects
// the whole struct if a field has no exported fields and no binary methods.
func TestTimeZone_GobRoundTrip(t *testing.T) {
	t.Parallel()

	type event struct {
		TimeZone tz.TimeZone
	}

	for _, name := range []string{"", "UTC", "America/New_York", "Asia/Tokyo", "Europe/London"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			original := event{TimeZone: mustLoadTimeZone(t, name)}

			var buf bytes.Buffer
			requireNoError(t, gob.NewEncoder(&buf).Encode(original))

			var decoded event
			requireNoError(t, gob.NewDecoder(&buf).Decode(&decoded))
			assertEqual(t, original, decoded)
		})
	}
}

func TestTimeZone_SQLRoundTrip(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"UTC", "America/New_York", "Asia/Tokyo", "Europe/London"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			original := mustLoadTimeZone(t, name)

			v, err := original.Value()
			requireNoError(t, err)

			var decoded tz.TimeZone
			requireNoError(t, decoded.Scan(v))
			assertEqual(t, original, decoded)
		})
	}
}
