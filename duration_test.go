package jsonutil_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/MarkRosemaker/jsonutil"
)

func TestDuration(t *testing.T) {
	type testDuration struct {
		Duration                 time.Duration  `json:"duration"`
		DurationPointer          *time.Duration `json:"durationPointer"`
		DurationOmitZero         time.Duration  `json:"durationOmitZero,omitzero"`
		DurationPointerOmitEmpty *time.Duration `json:"durationPointerOmitEmpty,omitempty"`
	}

	jsonOpts := json.JoinOptions(
		json.WithMarshalers(json.MarshalToFunc(jsonutil.DurationMarshalIntSeconds)),
		json.WithUnmarshalers(json.UnmarshalFromFunc(jsonutil.DurationUnmarshalIntSeconds)),
	)

	t.Run("EOF", func(t *testing.T) {
		out := &testDuration{}
		errSyn := &jsontext.SyntacticError{}

		if err := json.Unmarshal([]byte(`{"duration":`), out, jsonOpts); err == nil {
			t.Fatalf("expected error")
		} else if !errors.As(err, &errSyn) {
			t.Fatalf("expected error to be a semantic error, got: %v", err)
		} else if want := `unexpected EOF`; errSyn.Err.Error() != want {
			t.Fatalf("expected syntactic error be %s, got: %#v", want, errSyn.Err)
		}
	})

	t.Run("not an int", func(t *testing.T) {
		out := &testDuration{}
		errSem := &json.SemanticError{}

		if err := json.Unmarshal([]byte(`{"duration": "3"}`), out, jsonOpts); err == nil {
			t.Fatalf("expected error")
		} else if !errors.As(err, &errSem) {
			t.Fatalf("expected error to be a semantic error, got: %v", err)
		} else if tpInt := reflect.TypeFor[int64](); errSem.GoType != tpInt {
			t.Fatalf("expected semantic error to have type %s, got: %s", tpInt, errSem.GoType)
		}
	})

	t.Run("null", func(t *testing.T) {
		out := &testDuration{}
		if err := json.Unmarshal([]byte(`{"duration":null,"durationPointer":null,"durationOmitZero":null,"durationPointerOmitEmpty":null}`), out, jsonOpts); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	u := 30 * time.Second

	for i, tc := range []struct {
		in  testDuration
		out string
	}{
		{testDuration{}, `{"duration":0,"durationPointer":null}`},
		{
			testDuration{Duration: u, DurationPointer: &u, DurationOmitZero: u, DurationPointerOmitEmpty: &u},
			`{"duration":30,"durationPointer":30,"durationOmitZero":30,"durationPointerOmitEmpty":30}`,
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

			var out testDuration
			if err := json.Unmarshal(b, &out, jsonOpts); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got, want := out.Duration.String(), tc.in.Duration.String(); got != want {
				t.Fatalf("want: %s, got: %s", want, got)
			}

			if got, want := out.DurationOmitZero.String(), tc.in.DurationOmitZero.String(); got != want {
				t.Fatalf("want: %s, got: %s", want, got)
			}

			for _, tt := range []struct{ got, want *time.Duration }{
				{out.DurationPointer, tc.in.DurationPointer},
				{out.DurationPointerOmitEmpty, tc.in.DurationPointerOmitEmpty},
			} {
				switch {
				case tt.got == nil && tt.want != nil:
					t.Fatalf("expected non-nil DurationPointer")
				case tt.got != nil && tt.want == nil:
					t.Fatalf("expected nil DurationPointer")
				case tt.got != nil && tt.want != nil:
					if tt.got.String() != tt.want.String() {
						t.Fatalf("want: %s, got: %s", tt.want, tt.got)
					}
				}
			}
		})
	}
}

// TestDurationIntMilli writes and reads durations of milliseconds, all of them or, by member name, beside durations of
// seconds.
func TestDurationIntMilli(t *testing.T) {
	t.Parallel()

	type durations struct {
		Dwell    time.Duration   `json:"dwellMs"`
		Steps    []time.Duration `json:"stepsMs"`
		Interval time.Duration   `json:"interval"`
	}

	want := durations{Dwell: 10 * time.Second, Steps: []time.Duration{250 * time.Millisecond}, Interval: time.Minute}

	opts := json.JoinOptions(
		json.WithMarshalers(json.JoinMarshalers(
			json.MarshalToFunc(jsonutil.DurationMarshalIntMilliFor("dwellMs", "stepsMs")),
			json.MarshalToFunc(jsonutil.DurationMarshalIntSeconds),
		)),
		json.WithUnmarshalers(json.JoinUnmarshalers(
			json.UnmarshalFromFunc(jsonutil.DurationUnmarshalIntMilliFor("dwellMs", "stepsMs")),
			json.UnmarshalFromFunc(jsonutil.DurationUnmarshalIntSeconds),
		)),
	)

	b, err := json.Marshal(want, opts)
	if err != nil {
		t.Fatal(err)
	}

	if got := string(b); got != `{"dwellMs":10000,"stepsMs":[250],"interval":60}` {
		t.Fatalf("got %s", got)
	}

	var got durations
	if err := json.Unmarshal(b, &got, opts); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	all := json.JoinOptions(
		json.WithMarshalers(json.MarshalToFunc(jsonutil.DurationMarshalIntMilli)),
		json.WithUnmarshalers(json.UnmarshalFromFunc(jsonutil.DurationUnmarshalIntMilli)),
	)

	var d time.Duration
	if err := json.Unmarshal([]byte(`1500`), &d, all); err != nil || d != 1500*time.Millisecond {
		t.Fatalf("got %s, %v", d, err)
	}

	if err := json.Unmarshal([]byte(`"1500"`), &d, all); err == nil {
		t.Fatal("a string: expected an error")
	}
}

func TestDurationString(t *testing.T) {
	t.Parallel()

	opts := json.JoinOptions(
		json.WithMarshalers(json.MarshalToFunc(jsonutil.DurationMarshalString)),
		json.WithUnmarshalers(json.UnmarshalFromFunc(jsonutil.DurationUnmarshalString)),
	)

	want := 90 * time.Minute

	b, err := json.Marshal(want, opts)
	if err != nil {
		t.Fatal(err)
	}

	if string(b) != `"1h30m0s"` {
		t.Fatalf(`got %s, want "1h30m0s"`, b)
	}

	for _, in := range []string{string(b), `"1h30m"`} {
		var got time.Duration
		if err := json.Unmarshal([]byte(in), &got, opts); err != nil {
			t.Fatal(err)
		}

		if got != want {
			t.Fatalf("got %s, want %s", got, want)
		}
	}

	for _, in := range []string{`5`, `"soon"`} {
		var got time.Duration
		if err := json.Unmarshal([]byte(in), &got, opts); err == nil {
			t.Fatalf("%s: expected error, got %s", in, got)
		}
	}
}
