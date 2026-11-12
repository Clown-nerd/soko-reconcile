package ledger

import (
	"errors"
	"testing"
	"time"
)

func validTransaction() Transaction {
	return Transaction{
		Provider:          " M-PESA ",
		ProviderReference: "QAB123XYZ",
		OccurredAt:        time.Date(2026, time.November, 12, 9, 0, 0, 0, time.FixedZone("EAT", 3*60*60)),
		AmountMinor:       125000,
		Currency:          "kes",
		Direction:         Incoming,
	}
}

func TestCreateNormalizesAndStoresTransaction(t *testing.T) {
	store := NewMemoryStore()
	created, err := store.Create(validTransaction())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID != "txn_000001" || created.Provider != "m-pesa" || created.Currency != "KES" {
		t.Fatalf("Create() returned unexpected transaction: %+v", created)
	}
	if created.OccurredAt.Location() != time.UTC {
		t.Fatalf("OccurredAt location = %v, want UTC", created.OccurredAt.Location())
	}
	if got := len(store.List()); got != 1 {
		t.Fatalf("List() length = %d, want 1", got)
	}
}

func TestCreateRejectsDuplicateProviderReference(t *testing.T) {
	store := NewMemoryStore()
	if _, err := store.Create(validTransaction()); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(validTransaction()); !errors.Is(err, ErrDuplicateReference) {
		t.Fatalf("second Create() error = %v, want ErrDuplicateReference", err)
	}
}

func TestCreateRejectsInvalidMoneyAndDirection(t *testing.T) {
	for name, mutate := range map[string]func(*Transaction){
		"zero amount":           func(tx *Transaction) { tx.AmountMinor = 0 },
		"negative amount":       func(tx *Transaction) { tx.AmountMinor = -1 },
		"unsupported currency":  func(tx *Transaction) { tx.Currency = "USD" },
		"unsupported direction": func(tx *Transaction) { tx.Direction = "sideways" },
	} {
		t.Run(name, func(t *testing.T) {
			tx := validTransaction()
			mutate(&tx)
			if _, err := NewMemoryStore().Create(tx); !errors.Is(err, ErrInvalidTransaction) {
				t.Fatalf("Create() error = %v, want ErrInvalidTransaction", err)
			}
		})
	}
}
