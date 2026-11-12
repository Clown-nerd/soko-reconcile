package ledger

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidTransaction = errors.New("invalid transaction")
	ErrDuplicateReference = errors.New("provider reference already exists")
)

type Direction string

const (
	Incoming Direction = "in"
	Outgoing Direction = "out"
)

// Transaction is one imported payment-provider record. AmountMinor avoids
// floating-point rounding when storing money.
type Transaction struct {
	ID                string    `json:"id"`
	Provider          string    `json:"provider"`
	ProviderReference string    `json:"provider_reference"`
	OccurredAt        time.Time `json:"occurred_at"`
	AmountMinor       int64     `json:"amount_minor"`
	Currency          string    `json:"currency"`
	Direction         Direction `json:"direction"`
}

// Validate normalizes fields whose spelling is not part of the provider's
// reference, then checks the minimum data needed for reconciliation.
func (t Transaction) Validate() (Transaction, error) {
	t.Provider = strings.ToLower(strings.TrimSpace(t.Provider))
	t.ProviderReference = strings.TrimSpace(t.ProviderReference)
	t.Currency = strings.ToUpper(strings.TrimSpace(t.Currency))
	if t.Provider == "" || t.ProviderReference == "" || t.OccurredAt.IsZero() || t.AmountMinor <= 0 {
		return Transaction{}, ErrInvalidTransaction
	}
	if t.Currency != "KES" || (t.Direction != Incoming && t.Direction != Outgoing) {
		return Transaction{}, ErrInvalidTransaction
	}
	t.OccurredAt = t.OccurredAt.UTC()
	return t, nil
}
