# Work Calendar

A local Go CLI that shifts a calendar date by a signed number of working days. It uses only the standard library and takes non-working and extra working dates as explicit inputs.

## Run

Use Go 1.22 or later. From this directory:

```sh
go run . -from 2026-02-06 -days 2 -closed 2026-02-09
```

The result is `2026-02-11`: Saturday and Sunday are skipped, Monday is explicitly closed, and Tuesday and Wednesday are counted. This is a fictional closure.

- A nonzero offset excludes the starting day. A negative offset counts backward; zero returns the starting date unchanged.
- Monday through Friday are working days by default. Use comma-separated `-closed` dates for closures and `-open` dates for exceptions such as a working Saturday. The same date cannot appear in both lists.
- The compiled program uses exit code 2 for invalid input and 1 if it cannot write the result.

## Limits and practice

The CLI accepts years 0001 to 9999, offsets from -3660 to +3660, and up to 730 entries (16 KiB) per date list. It uses Gregorian calendar dates, not clock times. It does not download a holiday calendar or model jurisdiction-specific deadlines, business hours, or time zones.

**Practice:** Add a configurable set of weekly working days. Test a four-day workweek and reject configurations that would never find a working day.

```sh
go test ./...
go vet ./...
```

Built with AI assistance as a backend portfolio exercise.
