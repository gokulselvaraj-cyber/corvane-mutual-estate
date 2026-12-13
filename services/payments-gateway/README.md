# payments-gateway

Consumes `claims.approved.v1`, pays the claimant through the ClearRiver Bank Payouts API v2, records the
payment in `claims.payment` and publishes `payments.settled.v1` (claims-service marks the claim PAID).

* Outbound call: 5 s timeout, up to 3 retries with exponential back-off, circuit breaker (opens after
  5 consecutive failures, half-open after 60 s).
* Idempotency: the claim id + approval sequence is the `idempotency_key`; ClearRiver dedupes on the
  `Idempotency-Key` header and we keep a unique index on `claims.payment.idempotency_key`.
* Returned payouts: ClearRiver posts a signed notice to `POST /webhooks/clearriver/returns`
  (`internal/returns`). The payment becomes `RETURNED` and `payments.returned.v1` is published. Re-issue stays
  manual (ops/runbooks/payout-returned.md, ADR-0014).
* Tests: `go test ./...` (payout keys and the breaker, return-notice signatures); run in CI. Owner: team-payments.
