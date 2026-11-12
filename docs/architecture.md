# Architecture

## Product boundary

Soko Reconcile is intended to help a small business import its own sales and payment records, match them, and investigate differences. It is not a payment processor, bank connection, accounting authority, or source of financial advice.

## Current slice

```text
HTTP clients
     |
     v
net/http handlers  --->  in-memory transaction store
     |
     +-- validation and JSON error responses
```

The HTTP layer owns request parsing and status codes. The ledger package owns transaction rules and duplicate detection. Keeping these responsibilities separate makes it possible to replace the in-memory store with a durable repository later without changing the API contract.

## Transaction rules

- Store money as an integer number of minor units.
- Accept KES only in the first version.
- Require provider, provider reference, occurrence time, positive amount, and direction.
- Treat the pair `(provider, provider_reference)` as an idempotency key.
- Return a conflict for repeated keys; never silently overwrite an imported record.
- Preserve the original occurrence timestamp and normalize it to UTC in responses.

## Planned evolution

1. Define import batches and parse documented CSV formats from synthetic fixtures.
2. Add durable storage and migrations with explicit transaction boundaries.
3. Implement explainable matching between provider transactions and merchant sales.
4. Add a review queue for unmatched and ambiguous records, with an append-only audit trail.
5. Add authentication, tenant isolation, retention controls, and operational monitoring before handling real data.

Do not connect to a live payment account or accept real personal data until security, consent, retention, and access controls have been designed and reviewed.
