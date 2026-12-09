package jsonutil_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"testing"
	"time"

	"cloud.google.com/go/civil"
	"github.com/MarkRosemaker/jsonutil"
)

func TestUnixDate(t *testing.T) {
	type testDate struct {
		Date                 civil.Date  `json:"date"`
		DatePointer          *civil.Date `json:"datePointer"`
		DateOmitZero         civil.Date  `json:"dateOmitZero,omitzero"`
		DatePointerOmitEmpty *civil.Date `json:"datePointerOmitEmpty,omitempty"`
	}

	jsonOpts := json.JoinOptions(
		json.WithMarshalers(json.MarshalToFunc(jsonutil.DateMarshalIntUnix)),
		json.WithUnmarshalers(json.UnmarshalFromFunc(jsonutil.DateUnmarshalIntUnix)),
	)

	t.Run("EOF", func(t *testing.T) {
		out := &testDate{}
		errSyn := &jsontext.SyntacticError{}

		if err := json.Unmarshal([]byte(`{"date":`), out, jsonOpts); err == nil {
			t.Fatalf("expected error")
		} else if !errors.As(err, &errSyn) {
			t.Fatalf("expected error to be a semantic error, got: %v", err)
		} else if want := `unexpected EOF`; errSyn.Err.Error() != want {
			t.Fatalf("expected syntactic error be %s, got: %#v", want, errSyn.Err)
		}
	})

	t.Run("not an int", func(t *testing.T) {
		out := &testDate{}
		errSem := &json.SemanticError{}

		if err := json.Unmarshal([]byte(`{"date": "3"}`), out, jsonOpts); err == nil {
			t.Fatalf("expected error")
		} else if !errors.As(err, &errSem) {
			t.Fatalf("expected error to be a semantic error, got: %v", err)
		} else if tpInt := reflect.TypeFor[int64](); errSem.GoType != tpInt {
			t.Fatalf("expected semantic error to have type %s, got: %s", tpInt, errSem.GoType)
		}
	})

	t.Run("null", func(t *testing.T) {
		out := &testDate{}
		if err := json.Unmarshal([]byte(`{"date":null,"datePointer":null,"dateOmitZero":null,"datePointerOmitEmpty":null}`), out, jsonOpts); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	now := time.Now().UTC().Truncate(time.Hour * 24)
	today := civil.DateOf(now)
	todayUnix := now.Unix()

	for i, tc := range []struct {
		in  testDate
		out string
	}{
		{testDate{}, `{"date":0,"datePointer":null}`},
		{
			testDate{Date: today, DatePointer: &today, DateOmitZero: today, DatePointerOmitEmpty: &today},
			fmt.Sprintf(`{"date":%[1]d,"datePointer":%[1]d,"dateOmitZero":%[1]d,"datePointerOmitEmpty":%[1]d}`, todayUnix),
		},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			b, err := json.Marshal(tc.in, jsonOpts)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if string(b) != tc.out {
				t.Fatalf("want: %s, got: %s", tc.out, string(b))
			}

			var out testDate
			if err := json.Unmarshal(b, &out, jsonOpts); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got, want := out.Date, tc.in.Date; got.Compare(want) != 0 {
				t.Fatalf("want: %s, got: %s", want, got)
			}

			if got, want := out.DateOmitZero, tc.in.DateOmitZero; got.Compare(want) != 0 {
				t.Fatalf("want: %s, got: %s", want, got)
			}

			for _, tt := range []struct{ got, want *civil.Date }{
				{out.DatePointer, tc.in.DatePointer},
				{out.DatePointerOmitEmpty, tc.in.DatePointerOmitEmpty},
			} {
				switch {
				case tt.got == nil && tt.want != nil:
					t.Fatalf("expected non-nil DatePointer")
				case tt.got != nil && tt.want == nil:
					t.Fatalf("expected nil DatePointer")
				case tt.got != nil && tt.want != nil:
					if tt.got.Compare(*tt.want) != 0 {
						t.Fatalf("want: %s, got: %s", tt.want, tt.got)
					}
				}
			}
		})
	}
}

func TestDateUnmarshalIntUnix_UTC(t *testing.T) {
	t.Setenv("TZ", "America/Los_Angeles")

	var d civil.Date
	if err := json.Unmarshal([]byte(`1759190400`), &d, json.WithUnmarshalers(json.UnmarshalFromFunc(jsonutil.DateUnmarshalIntUnix))); err != nil {
		t.Fatal(err)
	}

	if want := (civil.Date{Year: 2025, Month: time.September, Day: 30}); d != want {
		t.Errorf("got %s, want %s: midnight UTC is that day wherever the reader is", d, want)
	}
}

func TestDateBasic(t *testing.T) {
	t.Parallel()

	type event struct {
		Day  civil.Date `json:"day"`
		Next civil.Date `json:"next"`
	}

	day := civil.Date{Year: 2026, Month: time.March, Day: 20}

	for _, tc := range []struct {
		name string
		opts json.Options
		want string
	}{
		{"every date", json.JoinOptions(
			json.WithMarshalers(json.MarshalToFunc(jsonutil.DateMarshalBasic)),
			json.WithUnmarshalers(json.UnmarshalFromFunc(jsonutil.DateUnmarshalBasic)),
		), `{"day":"20260320","next":"20260320"}`},
		{"one member", json.JoinOptions(
			json.WithMarshalers(json.MarshalToFunc(jsonutil.DateMarshalBasicFor("day"))),
			json.WithUnmarshalers(json.UnmarshalFromFunc(jsonutil.DateUnmarshalBasicFor("day"))),
		), `{"day":"20260320","next":"2026-03-20"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			b, err := json.Marshal(event{Day: day, Next: day}, tc.opts)
			if err != nil {
				t.Fatal(err)
			}

			if string(b) != tc.want {
				t.Fatalf("got %s, want %s", b, tc.want)
			}

			var out event
			if err := json.Unmarshal(b, &out, tc.opts); err != nil {
				t.Fatal(err)
			}

			if out.Day != day || out.Next != day {
				t.Errorf("got %+v, want both %s", out, day)
			}
		})
	}

	for _, in := range []string{`"2026-03-20"`, `"20261320"`, `"20260230"`, `"2026032"`, `"2026032x"`, `20260320`} {
		var d civil.Date
		if err := json.Unmarshal([]byte(in), &d, json.WithUnmarshalers(json.UnmarshalFromFunc(jsonutil.DateUnmarshalBasic))); err == nil {
			t.Errorf("%s: got no error, but %s", in, d)
		}
	}

	opts := json.JoinOptions(
		json.WithMarshalers(json.MarshalToFunc(jsonutil.DateMarshalBasic)),
		json.WithUnmarshalers(json.UnmarshalFromFunc(jsonutil.DateUnmarshalBasic)),
	)

	out := event{Day: day}
	if err := json.Unmarshal([]byte(`{"day":null}`), &out, opts); err != nil {
		t.Fatal(err)
	} else if !out.Day.IsZero() {
		t.Errorf("null: got %s, want the zero date", out.Day)
	}

	if b, err := json.Marshal(event{}, opts); err != nil {
		t.Fatal(err)
	} else if want := `{"day":null,"next":null}`; string(b) != want {
		t.Errorf("the zero date: got %s, want %s", b, want)
	}

	if _, err := json.Marshal(civil.Date{Year: 12026, Month: 1, Day: 1}, json.WithMarshalers(json.MarshalToFunc(jsonutil.DateMarshalBasic))); err == nil {
		t.Error("a year of five digits: got no error")
	}
}

func TestUnmarshalEmptyAsZero(t *testing.T) {
	t.Parallel()

	type event struct {
		Day civil.Date `json:"day"`
		At  time.Time  `json:"at"`
	}

	opts := json.WithUnmarshalers(json.JoinUnmarshalers(
		json.UnmarshalFromFunc(jsonutil.DateUnmarshalEmptyAsZero),
		json.UnmarshalFromFunc(jsonutil.TimeUnmarshalEmptyAsZero),
	))

	// a value already set shows that the empty string resets it
	out := event{Day: civil.Date{Year: 1, Month: 1, Day: 1}, At: time.Unix(1, 0)}
	if err := json.Unmarshal([]byte(`{"day":"","at":""}`), &out, opts); err != nil {
		t.Fatal(err)
	}

	if !out.Day.IsZero() || !out.At.IsZero() {
		t.Errorf("got %+v, want the zero date and time", out)
	}

	if err := json.Unmarshal([]byte(`{"day":"1999-10-15","at":"1999-10-15T10:00:00Z"}`), &out, opts); err != nil {
		t.Fatal(err)
	}

	if want := (event{
		Day: civil.Date{Year: 1999, Month: time.October, Day: 15},
		At:  time.Date(1999, time.October, 15, 10, 0, 0, 0, time.UTC),
	}); out.Day != want.Day || !out.At.Equal(want.At) {
		t.Errorf("got %+v, want %+v", out, want)
	}

	for _, in := range []string{`{"day":"1999"}`, `{"at":"1999-10-15"}`} {
		if err := json.Unmarshal([]byte(in), &out, opts); err == nil {
			t.Errorf("%s: got no error", in)
		}
	}
}

func TestDateMarshalZeroAsNull(t *testing.T) {
	type dates struct {
		Date        civil.Date   `json:"date"`
		Pointer     *civil.Date  `json:"pointer"`
		OmitZero    civil.Date   `json:"omitZero,omitzero"`
		Basic       civil.Date   `json:"basic"`
		BasicZero   civil.Date   `json:"basicZero"`
		InSliceZero []civil.Date `json:"inSlice"`
	}

	jsonOpts := json.WithMarshalers(json.JoinMarshalers(
		json.MarshalToFunc(jsonutil.DateMarshalBasicFor("basic")),
		json.MarshalToFunc(jsonutil.DateMarshalZeroAsNull),
	))

	day := civil.Date{Year: 2026, Month: 11, Day: 11}
	in := dates{Pointer: &civil.Date{}, Basic: day, InSliceZero: []civil.Date{{}, day}}

	b, err := json.Marshal(in, jsonOpts)
	if err != nil {
		t.Fatal(err)
	}

	want := `{"date":null,"pointer":null,"basic":"20261111","basicZero":null,"inSlice":[null,"2026-11-11"]}`
	if string(b) != want {
		t.Fatalf("got  %s\nwant %s", b, want)
	}

	var out dates
	if err := json.Unmarshal(b, &out, json.WithUnmarshalers(json.UnmarshalFromFunc(jsonutil.DateUnmarshalBasicFor("basic")))); err != nil {
		t.Fatal(err)
	}

	if !out.Date.IsZero() || out.Pointer != nil || out.Basic != day || !out.InSliceZero[0].IsZero() {
		t.Fatalf("read back as %+v", out)
	}
}
