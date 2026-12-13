# ADR-0014: Record returned payouts in payments-gateway

Status: Accepted, 9 Dec 2026

## Context
When a receiving bank sends a payout back, nothing in our systems knows. The claims handler finds it in the ClearRiver
portal, often days later (`ops/runbooks/payout-returned.md`), and `claims.payment` still says SETTLED.

## Decision
- ClearRiver posts a signed notice for each returned payout to payments-gateway `POST /webhooks/clearriver/returns`.
  The signature is HMAC-SHA256 with a key held in Secret Manager (`clearriver-returns-signing-key-<env>`).
- payments-gateway marks the payment RETURNED (`data/postgres/006_payment_returned.sql`) and publishes
  `payments.returned.v1` (`contracts/avro/payment-returned.avsc`).
- Re-issue stays manual: the handler confirms the payee's bank details with the customer and approves again with a
  new `approvalSeq`, so the idempotency key differs from the returned payout.

## Consequences
- `payments.returned.v1` has no consumer until claims-service reads it (planned 2027). Until then the handler still
  works from the portal, but the payment row is correct.
- The claim stays APPROVED after a return; it is not moved back to REFERRED.
