# Dependency Planner

A Go CLI that reads a JSON task graph and groups tasks into stages. Tasks in a stage can run concurrently; all their prerequisites are in earlier stages. The CLI plans only. It never runs tasks or invokes external tools.

## Run

Use Go 1.22 or later. From this directory:

```sh
go run . < example.json
```

```json
{"stages":[["compile","lint"],["test"],["package"]]}
```

The planner sorts each stage alphabetically, even when input tasks are shuffled. It rejects duplicate names and dependencies, unknown prerequisites, self-dependencies, and cycles. Cycle errors list blocked tasks, which may include downstream tasks that are not themselves in a cycle. Invalid input exits with code 2 and does not emit a partial plan. Input/output errors exit with code 1.

## Limits and practice

The graph is read from stdin, limited to 256 KiB and 500 tasks, with lowercase ASCII identifiers of up to 48 characters. Stages are synchronization barriers, so this plan does not try to minimize runtime for tasks with different durations.

**Practice:** Add a duration per task and compute the earliest start and finish times without stage barriers. Test a graph in which a short task can unblock its dependent while an unrelated long task is still running.

```sh
go test ./...
go vet ./...
```

Built with AI assistance as a backend portfolio exercise.
