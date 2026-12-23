# Roadmap

- **All values of a header:** `HTTPHeaderMarshal` writes only the first value of a key, so a
  second `Set-Cookie` is lost. It could write a list where there are several, which
  `HTTPHeaderUnmarshal` already reads.
- **Durations that are too long:** a number of seconds beyond some 292 years overflows and is
  read as another duration, without an error. The integer unmarshalers could report it.
- **Null in every unmarshaler:** most read null as the zero value, but
  `Float64UnmarshalStringOrNumber` leaves the value as it is and `DurationUnmarshalString`
  fails.
- **`WriteFile` in one step:** a full disk or a crash while it writes leaves half a file.
  Writing beside it and renaming would keep the old one.
