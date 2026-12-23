package jsonutil_test

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/MarkRosemaker/jsonutil"
)

// Several types at once: join the functions of each.
func Example() {
	opts := json.JoinOptions(
		json.WithMarshalers(json.JoinMarshalers(
			json.MarshalToFunc(jsonutil.URLMarshal),
			json.MarshalToFunc(jsonutil.DurationMarshalIntSeconds),
		)),
		json.WithUnmarshalers(json.JoinUnmarshalers(
			json.UnmarshalFromFunc(jsonutil.URLUnmarshal),
			json.UnmarshalFromFunc(jsonutil.DurationUnmarshalIntSeconds),
		)),
	)

	type Video struct {
		Link   url.URL       `json:"link"`
		Length time.Duration `json:"length"`
	}

	var v Video
	if err := json.Unmarshal([]byte(`{"link":"https://example.com/v/1","length":90}`), &v, opts); err != nil {
		panic(err)
	}

	fmt.Println(v.Link.Host, v.Length)

	res, err := json.Marshal(v, opts)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(res))
	// Output:
	// example.com 1m30s
	// {"link":"https://example.com/v/1","length":90}
}

func ExampleOrderedMapMarshal() {
	type myMap map[string]int

	res, err := json.Marshal(myMap{"foo": 1, "bar": 2},
		json.WithMarshalers(json.MarshalToFunc(jsonutil.OrderedMapMarshal[myMap])))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(res))
	// Output: {"bar":2,"foo":1}
}

func ExampleHTTPHeaderMarshal() {
	res, err := json.Marshal(http.Header{"foo": {"bar"}, "baz": {"quux"}},
		json.WithMarshalers(json.MarshalToFunc(jsonutil.HTTPHeaderMarshal)))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(res))
	// Output: {"Baz":"quux","Foo":"bar"}
}

func ExampleFloat64UnmarshalStringOrNumber() {
	type Option struct {
		Strike float64 `json:"strike,string"`
	}

	for _, in := range []string{`{"strike":"9.5"}`, `{"strike":0.0}`} {
		var out Option
		if err := json.Unmarshal([]byte(in), &out, json.WithUnmarshalers(
			json.UnmarshalFromFunc(jsonutil.Float64UnmarshalStringOrNumber),
		)); err != nil {
			panic(err)
		}

		fmt.Println(out.Strike)
	}

	res, err := json.Marshal(Option{Strike: 52})
	if err != nil {
		panic(err)
	}

	fmt.Println(string(res))
	// Output:
	// 9.5
	// 0
	// {"strike":"52"}
}

func ExampleTimeMarshalIntUnixFor() {
	type Event struct {
		At      time.Time `json:"at"`
		Created time.Time `json:"created"`
	}

	t := time.Unix(1759190400, 0).UTC()

	res, err := json.Marshal(Event{At: t, Created: t},
		json.WithMarshalers(json.MarshalToFunc(jsonutil.TimeMarshalIntUnixFor("at"))))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(res))
	// Output: {"at":1759190400,"created":"2025-09-30T00:00:00Z"}
}
