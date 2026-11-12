# Development plan

The milestones describe work to do, not claims that the features already exist. Each milestone should be shaped by real user feedback and recorded in Git as it happens.

## 0.1 — Transaction API (in progress)

- Health and readiness endpoints
- Create and list KES payment transactions
- Validate required fields and reject duplicate provider references
- Document the API and establish CI checks

## 0.2 — Import batches

- Define an import-batch lifecycle and error model
- Parse one openly documented CSV format using synthetic fixtures
- Report row-level errors without losing valid rows
- Test duplicate imports and malformed data

## 0.3 — Durable ledger

- Select a database based on deployment needs
- Add schema migrations and repository interfaces
- Preserve atomicity when an import batch is committed
- Add backup and recovery documentation

## 0.4 — Reconciliation workflow

- Match provider records to merchant sales using explicit rules
- Explain each match and confidence factor
- Keep ambiguous and unmatched items for human review
- Record manual decisions in an append-only audit log

## 0.5 — Operational readiness

- Authentication and tenant isolation
- Data export and deletion controls
- Rate limits, structured redacted logs, metrics, and deployment guidance
- Threat model and security review before any real financial data is used

No milestone has a line-count or commit-count target. The project should grow only when a feature solves a real problem and the implementation can be explained and maintained by its contributors.
