package ledger

import (
	"fmt"
	"sync"
)

type Store interface {
	Create(Transaction) (Transaction, error)
	List() []Transaction
}

// MemoryStore is a process-local store for the first API slice. It is not
// suitable for durable or multi-instance use.
type MemoryStore struct {
	mu           sync.RWMutex
	nextID       uint64
	transactions []Transaction
	references   map[string]struct{}
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{references: make(map[string]struct{})}
}

func (s *MemoryStore) Create(transaction Transaction) (Transaction, error) {
	validated, err := transaction.Validate()
	if err != nil {
		return Transaction{}, err
	}
	key := validated.Provider + "\x00" + validated.ProviderReference

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.references[key]; exists {
		return Transaction{}, ErrDuplicateReference
	}
	s.nextID++
	validated.ID = fmt.Sprintf("txn_%06d", s.nextID)
	s.references[key] = struct{}{}
	s.transactions = append(s.transactions, validated)
	return validated, nil
}

func (s *MemoryStore) List() []Transaction {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Transaction(nil), s.transactions...)
}
