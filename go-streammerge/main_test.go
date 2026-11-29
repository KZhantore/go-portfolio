package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func src(name, data string) source {
	scanner := bufioFor(strings.NewReader(data))
	return source{name: name, scanner: scanner}
}

func TestMergeStableTiesAndOffsets(t *testing.T) {
	a := `{"ts":"2026-01-01T05:00:00+05:00","id":"a","value":9007199254740993}`
	b := `{"ts":"2026-01-01T00:00:00Z","id":"b"}`
	c := `{"ts":"2026-01-01T00:00:00.000000001Z","id":"c"}`
	d := `{"ts":"2026-01-01T00:00:00Z","id":"d"}`
	var out bytes.Buffer
	if err := merge([]source{src("a", a+"\n\n"+d+"\n"+c), src("empty", "\n"), src("b", b)}, &out); err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{a, d, b, c, ""}, "\n")
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestBadRecords(t *testing.T) {
	const good = `{"ts":"2026-01-01T00:00:01Z"}`
	for _, tc := range []struct{ data, part string }{
		{`{"ts":0}`, "events:1: expected a JSON object"},
		{`{}`, "events:1: expected a JSON object"},
		{`{"ts":"tomorrow"}`, "events:1: ts is not an RFC3339"},
		{good + "\n\n" + `{"ts":"2026-01-01T00:00:00Z"}`, "events:3: timestamps must be nondecreasing"},
		{"{\"ts\":\"0001-01-01T00:00:00Z\"}\n{\"ts\":\"0000-12-31T23:59:59Z\"}", "events:2: timestamps must be nondecreasing"},
		{strings.Repeat("x", maxLine+10), "events:1: bufio.Scanner"},
	} {
		err := merge([]source{src("events", tc.data)}, io.Discard)
		if err == nil || !strings.Contains(err.Error(), tc.part) {
			t.Errorf("error %v, want %q", err, tc.part)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "events.jsonl")
	const line = `{"ts":"2026-01-01T00:00:00Z"}`
	if err := os.WriteFile(path, []byte(line), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		out  io.Writer
		code int
		part string
	}{
		{nil, io.Discard, 2, "provide 1 to 32"},
		{make([]string, maxInputs+1), io.Discard, 2, "provide 1 to 32"},
		{[]string{"--help"}, nil, 0, "Usage:"},
		{[]string{filepath.Join(dir, "missing")}, io.Discard, 1, "missing"},
		{[]string{dir}, io.Discard, 1, "regular file"},
		{[]string{path}, nil, 0, line + "\n"},
		{[]string{path}, failingWriter{}, 1, "write merged events"},
	} {
		var out, errs bytes.Buffer
		writer := tc.out
		if writer == nil {
			writer = &out
		}
		if got := run(tc.args, writer, &errs); got != tc.code || !strings.Contains(out.String()+errs.String(), tc.part) {
			t.Errorf("got stdout=%q stderr=%q code=%d, want %q and %d", out.String(), errs.String(), got, tc.part, tc.code)
		}
	}
}
