# Soko Reconcile

Soko Reconcile is an early-stage reconciliation service for small Kenyan businesses. It is being built to help merchants compare payment-provider records with their own sales records, find unmatched payments, and explain settlement differences.

The first development slice is an HTTP API for recording and listing payment transactions. It uses an in-memory store, so data is lost when the process exits. Durable storage, statement imports, matching rules, and a user interface are planned work, not current features.

## Current status

- Go HTTP service with health and readiness endpoints
- Transaction creation and listing endpoints
- Validation and duplicate provider-reference handling
- In-memory storage for the initial development slice

This is a development project. It has not been used in production and does not connect to Safaricom or any bank. Example data must be synthetic; never commit real customer statements, phone numbers, credentials, or personal data.

## Run locally

```sh
go run ./cmd/ledgerd
```

The server listens on `127.0.0.1:8080` by default. Set `ADDR` to change the listen address.

Create a transaction:

```sh
curl -X POST http://127.0.0.1:8080/api/v1/transactions \
  -H 'Content-Type: application/json' \
  -d '{"provider":"mpesa","provider_reference":"QAB123XYZ","occurred_at":"2026-11-12T09:00:00Z","amount_minor":125000,"currency":"KES","direction":"in"}'
```

`amount_minor` is an integer in the smallest currency unit (cents). The service currently accepts KES only. Repeating a provider and reference pair returns `409 Conflict` to prevent accidental duplicate imports.

List recorded transactions:

```sh
curl http://127.0.0.1:8080/api/v1/transactions
```

## Development

The project uses only the Go standard library in this first slice.

```sh
gofmt -w ./cmd ./internal
go test ./...
go vet ./...
```

See [architecture](docs/architecture.md), [development plan](docs/roadmap.md), and [contribution notes](CONTRIBUTING.md) for the current design and next milestones.

## Rights and authorship

The initial scaffold and implementation are AI-assisted. Future contributors should describe their own work accurately in commits and project materials. This repository makes no claim about commercial use, production readiness, or eligibility for any codebase licensing program. A license has not been selected yet.
