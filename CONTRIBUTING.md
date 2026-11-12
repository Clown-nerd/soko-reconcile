# Development notes

This repository is being developed as a real product experiment. Keep changes small enough to explain and review. Commit work when a change is complete; do not rewrite history to make the project appear older or larger.

## Before contributing

- Use synthetic payment records only.
- Keep amounts as integer minor units; never use floating point for money.
- Preserve provider references exactly as received, while keeping secrets and personal data out of logs.
- Add focused tests for new business rules and API behavior.
- Update the README or architecture notes when user-visible behavior changes.
- Record AI assistance honestly when describing authorship or preparing an external submission.

## Local checks

```sh
gofmt -w ./cmd ./internal
go test ./...
go vet ./...
```
