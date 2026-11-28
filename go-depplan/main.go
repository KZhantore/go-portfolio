package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
)

const maxInput = 256 << 10

var taskName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,47}$`)

type task struct {
	Name  string   `json:"name"`
	Needs []string `json:"needs"`
}

type manifest struct {
	Tasks []task `json:"tasks"`
}

type plan struct {
	Stages [][]string `json:"stages"`
}

// build groups independent tasks in sorted stages. A task only becomes
// eligible once all its prerequisites are in strictly earlier stages.
func build(tasks []task) (plan, error) {
	if len(tasks) == 0 || len(tasks) > 500 {
		return plan{}, errors.New("expected 1–500 tasks")
	}
	indegree := make(map[string]int, len(tasks))
	dependents := make(map[string][]string, len(tasks))
	for _, t := range tasks {
		if !taskName.MatchString(t.Name) {
			return plan{}, fmt.Errorf("invalid task name %q", t.Name)
		}
		if _, exists := indegree[t.Name]; exists {
			return plan{}, fmt.Errorf("duplicate task %q", t.Name)
		}
		indegree[t.Name] = 0
	}

	for _, t := range tasks {
		seen := make(map[string]bool)
		for _, need := range t.Needs {
			if _, exists := indegree[need]; !exists {
				return plan{}, fmt.Errorf("task %q needs unknown task %q", t.Name, need)
			}
			if need == t.Name {
				return plan{}, fmt.Errorf("task %q cannot depend on itself", t.Name)
			}
			if seen[need] {
				return plan{}, fmt.Errorf("task %q repeats dependency %q", t.Name, need)
			}
			seen[need] = true
			indegree[t.Name]++
			dependents[need] = append(dependents[need], t.Name)
		}
	}

	var ready []string
	for name, count := range indegree {
		if count == 0 {
			ready = append(ready, name)
		}
	}
	var out plan
	done := 0
	for len(ready) > 0 {
		sort.Strings(ready)
		out.Stages = append(out.Stages, ready)
		done += len(ready)
		var next []string
		for _, name := range ready {
			for _, child := range dependents[name] {
				indegree[child]--
				if indegree[child] == 0 {
					next = append(next, child)
				}
			}
		}
		ready = next
	}
	if done != len(tasks) {
		blocked := make([]string, 0, len(tasks)-done)
		for name, count := range indegree {
			if count > 0 {
				blocked = append(blocked, name)
			}
		}
		sort.Strings(blocked)
		return plan{}, fmt.Errorf("dependency cycle; blocked tasks: %v", blocked)
	}
	return out, nil
}

func run(in io.Reader, out, stderr io.Writer) int {
	// Read at most one byte over the limit to distinguish exact-size input
	// from truncation without trusting a content length.
	data, err := io.ReadAll(io.LimitReader(in, maxInput+1))
	if err != nil {
		fmt.Fprintf(stderr, "read input: %v\n", err)
		return 1
	}
	if len(data) > maxInput {
		fmt.Fprintln(stderr, "input exceeds 256 KiB")
		return 2
	}
	var m manifest
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		fmt.Fprintf(stderr, "invalid manifest: %v\n", err)
		return 2
	}
	if dec.Decode(new(any)) != io.EOF {
		fmt.Fprintln(stderr, "expected exactly one JSON manifest")
		return 2
	}
	p, err := build(m.Tasks)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if err := json.NewEncoder(out).Encode(p); err != nil {
		fmt.Fprintf(stderr, "write plan: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Stdin, os.Stdout, os.Stderr))
}
