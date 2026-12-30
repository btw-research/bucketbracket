# Working with BucketBracket

Use this checkout to bound a count or a nearest rank in recorded events.
Start with [the input examples](examples/), [the Go API](example_test.go)
and the [matrix reader](cmd/bucketbracket/matrix.go).

## Run a small case

Use Go 1.22 or later at the repository root. No external module is needed.
The commands print results and use the Go build cache. The optional
`go build` step in the README writes a local `bucketbracket` binary.

```sh
go run ./cmd/bucketbracket -at 1 -goal 1 -sum binary64 < examples/ambiguous.jsonl
go test ./...
go vet ./...
```

Expect a range from 1 to 2 out of 2 and verdict `unknown`. Two times
of 0.75 seconds and the pair 0.25, 1.25 have the same sum. Both meet
the deadline in only the first case. The tests and vet should exit zero.

Change `sum_text` from `"1.5"` to `"1"` in a copy of the input.
Expect the same 1–2 range. An independently known exact total of one
would force two successes. Treat `binary64` as a conservative enclosure.
See the [one-second
boundary case](README.md#two-requests). Recovering every possible bit
pattern of the original input is outside the model.

## Check the boundary

Run `go test ./cmd/bucketbracket -run '^TestHiddenCounter$' -v`.
The [worked comparison](METHOD.md#the-grafana-example) checks a
single public aggregate. Adding a justified rounded sum changes the
lower bound from 0 to 7,621 of 8,448. Leaving out the sum is safer when
the accumulation or transport is unknown.

The [Lean instructions](formal/README.md) check population inequalities
and conditional bounds on rounding. They do not verify the collector,
JSON parser or Go program. Keep timestamp tokens identical across the series used
and check continuity across scrapes. Discarded labels or correlations
cannot be recovered. No prediction about future requests follows.

Check [NOTICE](NOTICE) before reuse and [CITATION.cff](CITATION.cff) for
credit. Use synthetic examples when reporting a problem publicly.
