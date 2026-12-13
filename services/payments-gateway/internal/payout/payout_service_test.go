package payout

import (
	"testing"

	"go.uber.org/zap"
)

func TestIdempotencyKeyIsClaimAndApprovalSeq(t *testing.T) {
	if got := IdempotencyKey("CLM-000000417", 1); got != "CLM-000000417-1" {
		t.Fatalf("got %q", got)
	}
}

func TestReissueGetsANewKey(t *testing.T) {
	// A returned payout is re-issued under a new approval; ClearRiver must not dedupe it.
	if IdempotencyKey("CLM-000000417", 1) == IdempotencyKey("CLM-000000417", 2) {
		t.Fatal("re-issue reused the key of the returned payout")
	}
}

func TestBreakerStartsClosed(t *testing.T) {
	s := NewService(nil, nil, nil, 3, zap.NewNop())
	if s.BreakerOpen() {
		t.Fatal("breaker open before any call")
	}
}
