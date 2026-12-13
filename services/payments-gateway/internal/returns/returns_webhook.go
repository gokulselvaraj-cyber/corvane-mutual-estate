package returns

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/corvane/payments-gateway/internal/publisher"
	"github.com/corvane/payments-gateway/internal/store"
	"go.uber.org/zap"
)

// Notice is the body ClearRiver posts when a receiving bank sends a payout back
// (account closed, name mismatch, IBAN that does not validate).
type Notice struct {
	PayoutID   string    `json:"payoutId"`
	Reference  string    `json:"reference"`
	ReasonCode string    `json:"reasonCode"`
	ReturnedAt time.Time `json:"returnedAt"`
}

// Handler receives POST /webhooks/clearriver/returns (ADR-0014). It marks the payment RETURNED in
// claims.payment and publishes payments.returned.v1. It never re-issues a payout: a person confirms the
// payee's bank details first (ops/runbooks/payout-returned.md).
type Handler struct {
	key []byte
	db  *store.Store
	pub *publisher.Publisher
	log *zap.Logger
}

func NewHandler(signingKey string, db *store.Store, pub *publisher.Publisher, log *zap.Logger) *Handler {
	return &Handler{key: []byte(signingKey), db: db, pub: pub, log: log}
}

// ValidSignature checks the X-ClearRiver-Signature header: hex HMAC-SHA256 of the raw body.
func ValidSignature(key, body []byte, header string) bool {
	if len(key) == 0 || header == "" {
		return false
	}
	want, err := hex.DecodeString(header)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(body)
	return hmac.Equal(mac.Sum(nil), want)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if !ValidSignature(h.key, body, r.Header.Get("X-ClearRiver-Signature")) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var n Notice
	if err := json.Unmarshal(body, &n); err != nil || n.PayoutID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	claimID, err := h.db.MarkReturned(r.Context(), n.PayoutID, n.ReasonCode)
	if err != nil {
		h.log.Error("mark returned", zap.String("payout", n.PayoutID), zap.Error(err))
		w.WriteHeader(http.StatusServiceUnavailable) // ClearRiver retries the notice
		return
	}
	if claimID == "" {
		h.log.Warn("return for unknown or unsettled payout", zap.String("payout", n.PayoutID))
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if err := h.pub.Returned(r.Context(), publisher.PaymentReturned{ClaimID: claimID, PaymentRef: n.PayoutID,
		ReasonCode: n.ReasonCode, ReturnedAt: n.ReturnedAt}); err != nil {
		h.log.Error("publish returned", zap.String("claim", claimID), zap.Error(err))
	}
	w.WriteHeader(http.StatusAccepted)
}
