package main

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestBuildStableWaves(t *testing.T) {
	tasks := []task{
		{Name: "pack", Needs: []string{"test", "lint"}},
		{Name: "setup"},
		{Name: "lint", Needs: []string{"setup"}},
		{Name: "test", Needs: []string{"setup"}},
		{Name: "readme"},
	}
	want := [][]string{{"readme", "setup"}, {"lint", "test"}, {"pack"}}
	for i := 0; i < 2; i++ {
		got, err := build(tasks)
		if err != nil || !reflect.DeepEqual(got.Stages, want) {
			t.Fatalf("stages=%v err=%v, want %v", got.Stages, err, want)
		}
		slices.Reverse(tasks)
	}
}

func TestBuildInvalidGraphs(t *testing.T) {
	for _, tc := range []struct {
		tasks []task
		want  string
	}{
		{nil, "1–500 tasks"},
		{make([]task, 501), "1–500 tasks"},
		{[]task{{Name: "Invalid"}}, "invalid task name"},
		{[]task{{Name: "a"}, {Name: "a"}}, "duplicate task"},
		{[]task{{Name: "a", Needs: []string{"x"}}}, "unknown task"},
		{[]task{{Name: "a", Needs: []string{"a"}}}, "cannot depend on itself"},
		{[]task{{Name: "a", Needs: []string{"b", "b"}}, {Name: "b"}}, "repeats dependency"},
		{[]task{{Name: "z", Needs: []string{"a"}}, {Name: "b", Needs: []string{"a"}}, {Name: "a", Needs: []string{"b"}}, {Name: "free"}}, "blocked tasks: [a b z]"},
	} {
		got, err := build(tc.tasks)
		if err == nil || !strings.Contains(err.Error(), tc.want) || len(got.Stages) != 0 {
			t.Errorf("%q: got plan=%v, err=%v", tc.want, got, err)
		}
	}
}

func TestRun(t *testing.T) {
	const good = `{"tasks":[{"name":"release","needs":["package"]},{"name":"package"}]}`
	for _, tc := range []struct {
		input string
		code  int
		want  string
	}{
		{good, 0, `{"stages":[["package"],["release"]]}`},
		{good + strings.Repeat(" ", maxInput-len(good)), 0, `{"stages":[["package"],["release"]]}`},
		{"", 2, "invalid manifest"},
		{`{"tasks":[{"name":"a","surprise":true}]}`, 2, "unknown field"},
		{good + " {}", 2, "exactly one JSON manifest"},
		{strings.Repeat(" ", maxInput+1), 2, "256 KiB"},
		{`{"tasks":[]}`, 2, "1–500 tasks"},
	} {
		var out, stderr bytes.Buffer
		code := run(strings.NewReader(tc.input), &out, &stderr)
		if code != tc.code || !strings.Contains(out.String()+stderr.String(), tc.want) ||
			(code != 0 && out.Len() != 0) || (code == 0 && stderr.Len() != 0) {
			t.Errorf("input bytes=%d exit=%d out=%q err=%q", len(tc.input), code, out.String(), stderr.String())
		}
	}
}

type broken struct{}

func (broken) Read([]byte) (int, error)  { return 0, errors.New("broken") }
func (broken) Write([]byte) (int, error) { return 0, errors.New("broken") }

func TestIOErrors(t *testing.T) {
	if got := run(broken{}, io.Discard, io.Discard); got != 1 {
		t.Errorf("read error code=%d", got)
	}
	if got := run(strings.NewReader(`{"tasks":[{"name":"a"}]}`), broken{}, io.Discard); got != 1 {
		t.Errorf("write error code=%d", got)
	}
}
