package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestCalendar(t *testing.T) {
	for _, tc := range []struct {
		name, start, closed, opened, want string
		offset                            int
	}{
		{"weekend", "2026-02-06", "", "", "2026-02-09", 1},
		{"reverse and closure", "2026-02-10", "2026-02-09", "", "2026-02-06", -1},
		{"weekend override", "2026-02-06", "", "2026-02-07", "2026-02-07", 1},
		{"leap day", "2024-02-28", "", "", "2024-02-29", 1},
		{"zero on weekend", "2026-02-07", "", "", "2026-02-07", 0},
		{"start not counted", "2026-02-06", "2026-02-10, 2026-02-10", "", "2026-02-11", 2},
		{"year boundary", "2026-12-31", "2027-01-01", "", "2027-01-04", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := parseDate(tc.start)
			if err != nil {
				t.Fatal(err)
			}
			closed, err := parseDates(tc.closed)
			if err != nil {
				t.Fatal(err)
			}
			opened, err := parseDates(tc.opened)
			if err != nil {
				t.Fatal(err)
			}
			got, err := (calendar{closed, opened}).shift(d, tc.offset)
			if err != nil || got.Format(layout) != tc.want {
				t.Fatalf("got %v (%v), want %s", got, err, tc.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
		part string
	}{
		{[]string{"-from", "2026-02-06", "-days", "2", "-closed", "2026-02-09"}, 0, "2026-02-11\n"},
		{[]string{"-help"}, 0, "Usage"},
		{[]string{"-no-such-option"}, 2, "flag provided"},
		{[]string{"extra"}, 2, "positional"},
		{nil, 2, "YYYY-MM-DD"},
		{[]string{"-from", "2026-02-30"}, 2, "YYYY-MM-DD"},
		{[]string{"-from", "2026-02-06", "-closed", "2026-02-06,"}, 2, "-closed:"},
		{[]string{"-from", "2026-02-06", "-open", "bad"}, 2, "-open:"},
		{[]string{"-from", "2026-02-06", "-open", strings.Repeat("2026-02-06,", 730)}, 2, "exceeds"},
		{[]string{"-from", "2026-02-06", "-open", "2026-02-07", "-closed", "2026-02-07"}, 2, "both open and closed"},
		{[]string{"-from", "2026-02-06", "-days", "-3661"}, 2, "3660"},
		{[]string{"-from", "9999-12-31", "-days", "1"}, 2, "outside years"},
		{[]string{"-from", "0001-01-01", "-days", "-1"}, 2, "outside years"},
	} {
		var out, errOut bytes.Buffer
		code := run(tc.args, &out, &errOut)
		if code != tc.code || !strings.Contains(out.String()+errOut.String(), tc.part) || (code != 0 && out.Len() != 0) {
			t.Errorf("exit=%d stdout=%q stderr=%q; want %d %q", code, out.String(), errOut.String(), tc.code, tc.part)
		}
	}
}

type badWriter struct{}

func (badWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }
func TestWriteFailure(t *testing.T) {
	if got := run([]string{"-from", "2026-02-06"}, badWriter{}, io.Discard); got != 1 {
		t.Fatalf("exit %d, want 1", got)
	}
}
