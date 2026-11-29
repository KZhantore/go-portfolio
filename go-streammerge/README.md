# Stream Merge

A Go CLI that merges timestamp-sorted JSON Lines files into a single chronological stream. It keeps one next record per input in a min-heap, so it does not need to load the entire log into memory. It uses only the Go standard library.

## Run

Use Go 1.22 or later. From this directory:

```sh
go run . examples/worker-a.jsonl examples/worker-b.jsonl
```

```jsonl
{"ts":"2026-01-01T08:00:00Z","event":"received"}
{"ts":"2026-01-01T08:00:01Z","event":"processed"}
{"ts":"2026-01-01T08:00:02Z","event":"archived"}
```

Each nonblank line must be a JSON object with a timestamp in `ts` (RFC 3339, optional fractional seconds). Offsets are compared as instants. Equal timestamps preserve argument order and then line order. Other fields are copied as written, including large numbers. Output line endings are normalized.

## Limits and practice

At most 32 regular files are supported, with a scanner limit of 64 KiB per record including framing. Input files must already be sorted. If a file contains a late malformed or out-of-order event, the command stops with an error and earlier rows may already have been written. Redirect to a separate output file and keep it only after a successful exit. It does not deduplicate events or follow growing files.

**Practice:** Add an optional output path that writes to a temporary sibling file, then renames it only after a successful merge. Test that malformed input leaves a prior output intact.

```sh
go test ./...
go vet ./...
```

Built with AI assistance as a backend portfolio exercise.
