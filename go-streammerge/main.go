package main

import (
	"bufio"
	"bytes"
	"container/heap"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

const maxLine = 64 << 10
const maxInputs = 32

type source struct {
	name     string
	scanner  *bufio.Scanner
	line     int
	previous time.Time
	seen     bool
}

type entry struct {
	index int
	at    time.Time
	raw   []byte
}

type queue []entry

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	if q[i].at.Equal(q[j].at) {
		return q[i].index < q[j].index
	}
	return q[i].at.Before(q[j].at)
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)   { *q = append(*q, x.(entry)) }
func (q *queue) Pop() any {
	a := *q
	last := len(a) - 1
	item := a[last]
	a[last] = entry{}
	*q = a[:last]
	return item
}

func (s *source) next(index int) (entry, bool, error) {
	for s.scanner.Scan() {
		s.line++
		raw := s.scanner.Bytes()
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		var obj struct {
			Timestamp string `json:"ts"`
		}
		if err := json.Unmarshal(raw, &obj); err != nil || obj.Timestamp == "" {
			return entry{}, false, fmt.Errorf("%s:%d: expected a JSON object with a timestamp in ts", s.name, s.line)
		}
		at, err := time.Parse(time.RFC3339Nano, obj.Timestamp)
		if err != nil {
			return entry{}, false, fmt.Errorf("%s:%d: ts is not an RFC3339 timestamp", s.name, s.line)
		}
		if s.seen && at.Before(s.previous) {
			return entry{}, false, fmt.Errorf("%s:%d: timestamps must be nondecreasing", s.name, s.line)
		}
		s.previous, s.seen = at, true
		return entry{index, at, bytes.Clone(raw)}, true, nil
	}
	if err := s.scanner.Err(); err != nil {
		return entry{}, false, fmt.Errorf("%s:%d: %w", s.name, s.line+1, err)
	}
	return entry{}, false, nil
}

func merge(sources []source, out io.Writer) error {
	q := make(queue, 0, len(sources))
	for i := range sources {
		e, ok, err := sources[i].next(i)
		if err != nil {
			return err
		}
		if ok {
			q = append(q, e)
		}
	}
	heap.Init(&q)
	for q.Len() > 0 {
		e := heap.Pop(&q).(entry)
		if _, err := out.Write(append(e.raw, '\n')); err != nil {
			return fmt.Errorf("write merged events: %w", err)
		}
		next, ok, err := sources[e.index].next(e.index)
		if err != nil {
			return err
		}
		if ok {
			heap.Push(&q, next)
		}
	}
	return nil
}

func bufioFor(r io.Reader) *bufio.Scanner {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), maxLine)
	return scanner
}

func run(args []string, out, errOut io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(out, "Usage: streammerge INPUT.jsonl [INPUT.jsonl ...]")
		return 0
	}
	if len(args) == 0 || len(args) > maxInputs {
		fmt.Fprintln(errOut, "provide 1 to 32 JSONL files (or --help)")
		return 2
	}
	inputs := make([]source, 0, len(args))
	for _, path := range args {
		before, err := os.Stat(path)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		if !before.Mode().IsRegular() {
			fmt.Fprintf(errOut, "%s: expected a readable regular file\n", path)
			return 1
		}
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		defer f.Close()
		stat, err := f.Stat()
		if err != nil || !stat.Mode().IsRegular() {
			fmt.Fprintf(errOut, "%s: expected a readable regular file\n", path)
			return 1
		}
		scanner := bufioFor(f)
		inputs = append(inputs, source{name: path, scanner: scanner})
	}
	if err := merge(inputs, out); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
