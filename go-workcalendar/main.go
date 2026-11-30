package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const layout = "2006-01-02"
const maxOffset = 3660

type calendar struct {
	closed map[time.Time]bool
	opened map[time.Time]bool
}

func parseDate(raw string) (time.Time, error) {
	d, err := time.Parse(layout, raw)
	if err != nil || d.Year() < 1 || d.Format(layout) != raw {
		return time.Time{}, fmt.Errorf("expected a date in YYYY-MM-DD format: %q", raw)
	}
	return d, nil
}

func parseDates(raw string) (map[time.Time]bool, error) {
	dates := make(map[time.Time]bool)
	if strings.TrimSpace(raw) == "" {
		return dates, nil
	}
	// Also bounds memory before splitting a long flag value.
	if len(raw) > 16384 || strings.Count(raw, ",") >= 730 {
		return nil, errors.New("date list exceeds 730 entries or 16 KiB")
	}
	for _, item := range strings.Split(raw, ",") {
		d, err := parseDate(strings.TrimSpace(item))
		if err != nil {
			return nil, err
		}
		dates[d] = true
	}
	return dates, nil
}

func (c calendar) working(d time.Time) bool {
	if c.opened[d] {
		return true
	}
	return !c.closed[d] && d.Weekday() != time.Saturday && d.Weekday() != time.Sunday
}

func (c calendar) shift(d time.Time, n int) (time.Time, error) {
	if n < -maxOffset || n > maxOffset {
		return time.Time{}, errors.New("offset must be between -3660 and 3660")
	}
	step := 1
	if n < 0 {
		step, n = -1, -n
	}
	for n > 0 {
		d = d.AddDate(0, 0, step)
		if d.Year() < 1 || d.Year() > 9999 {
			return time.Time{}, errors.New("result outside years 0001–9999")
		}
		if c.working(d) {
			n--
		}
	}
	return d, nil
}

func run(args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("workcalendar", flag.ContinueOnError)
	flags.SetOutput(errOut)
	start := flags.String("from", "", "starting date (YYYY-MM-DD)")
	offset := flags.Int("days", 0, "signed working-day offset")
	closed := flags.String("closed", "", "extra non-working dates, comma-separated")
	opened := flags.String("open", "", "extra working dates, comma-separated")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(errOut, "unexpected positional arguments")
		return 2
	}
	d, err := parseDate(*start)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	c := calendar{}
	c.closed, err = parseDates(*closed)
	if err != nil {
		fmt.Fprintln(errOut, "-closed:", err)
		return 2
	}
	c.opened, err = parseDates(*opened)
	if err != nil {
		fmt.Fprintln(errOut, "-open:", err)
		return 2
	}
	for day := range c.opened {
		if c.closed[day] {
			fmt.Fprintln(errOut, "a date cannot be both open and closed")
			return 2
		}
	}
	result, err := c.shift(d, *offset)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	if _, err = fmt.Fprintln(out, result.Format(layout)); err != nil {
		fmt.Fprintln(errOut, "write result:", err)
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
