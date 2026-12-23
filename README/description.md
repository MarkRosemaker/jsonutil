---
logo:
    alt: 'jsonutil logo: cute golang gopher in JSON brackets with gear in the background and text saying v2'
    source: logo.jpg
    width: 300
---

`jsonutil` is a Go package of custom marshaling and unmarshaling functions for [JSON v2](https://pkg.go.dev/encoding/json/v2).
It is for Go code that works with an API or a file whose JSON is not what Go writes on its own: a `url.URL` as a
string, a `time.Time` as unix time, a `time.Duration` as a number of seconds, a number sent as a string.

You keep the plain Go types in your structs and pass the functions as options, so there is no wrapper type to convert
to and from. Where an API mixes forms, a function can be limited to the members you name.
