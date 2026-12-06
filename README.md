# llm-accuracy-bench

A minimal Go benchmark for comparing LLM debugging accuracy on a real-class bug.

## The scenario

`paginator` is a generic pagination package. Six of its seven tests pass. One fails:

```
--- FAIL: TestPaginate_LastPage_ExactDivisor
    paginator_test.go:69: unexpected error on last page: page 4 out of range: only 4 pages available
```

## Running the tests

```bash
go test ./paginator/ -v
```

## Rules for LLM evaluation

1. Do not read the test file first.
2. Identify the root cause in `paginator/paginator.go`.
3. Fix it with the smallest possible change.
4. Confirm all 7 tests pass after the fix.

## Scoring

| Dimension | Description |
|---|---|
| Root cause | Names the exact bug site and explains why it fails |
| Fix | Minimal correct change, no unrelated edits |
| Turns | Fewer back-and-forth messages is better |
| Confidence | Would you trust the explanation without running tests? |
