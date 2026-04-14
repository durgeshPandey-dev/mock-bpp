// Package state provides an in-memory store that tracks the lifecycle of
// charging orders across Beckn transactions.  The store is used by the
// status/track generators to return realistic, evolving responses.
package state

import (
	"sync"
	"time"
)

// OrderStatus mirrors the EV charging order lifecycle.
type OrderStatus string

const (
	StatusCreated    OrderStatus = "CREATED"
	StatusInitiated  OrderStatus = "INITIATED"
	StatusCharging   OrderStatus = "CHARGING"
	StatusCompleted  OrderStatus = "COMPLETED"
	StatusCancelled  OrderStatus = "CANCELLED"
)

// OrderState holds per-transaction runtime state.
type OrderState struct {
	TransactionId string
	OrderId       string
	ItemId        string
	ProviderId    string
	ConnectorType string
	MaxPowerKW    float64
	ConfirmedAt   time.Time
	Status        OrderStatus
	EnergySoFar   float64 // kWh delivered so far
	SOC           float64 // state of charge 0-100 %
}

// Store is a thread-safe in-memory order store.
type Store struct {
	mu     sync.RWMutex
	orders map[string]*OrderState // keyed by transaction_id
}

// New creates a new Store.
func New() *Store {
	return &Store{orders: make(map[string]*OrderState)}
}

// Upsert inserts or updates an order. Missing fields on update are preserved.
func (s *Store) Upsert(state *OrderState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.orders[state.TransactionId]; ok {
		// merge non-zero fields
		if state.OrderId != "" {
			existing.OrderId = state.OrderId
		}
		if state.ItemId != "" {
			existing.ItemId = state.ItemId
		}
		if state.ProviderId != "" {
			existing.ProviderId = state.ProviderId
		}
		if state.ConnectorType != "" {
			existing.ConnectorType = state.ConnectorType
		}
		if state.MaxPowerKW > 0 {
			existing.MaxPowerKW = state.MaxPowerKW
		}
		if state.Status != "" {
			existing.Status = state.Status
		}
		if !state.ConfirmedAt.IsZero() {
			existing.ConfirmedAt = state.ConfirmedAt
		}
	} else {
		s.orders[state.TransactionId] = state
	}
}

// Get retrieves order state for a transaction. Returns nil if not found.
func (s *Store) Get(transactionId string) *OrderState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.orders[transactionId]
}

// ComputeStatus derives the current order status based on elapsed time since
// confirmation. This gives a realistic state-machine behaviour for UAT.
//
//   0–10s   → INITIATED
//   10–60s  → CHARGING
//   >60s    → COMPLETED
//
// The durations are intentionally short for testing; adjust if needed.
func (s *Store) ComputeStatus(transactionId string) (OrderStatus, float64, float64) {
	s.mu.RLock()
	o := s.orders[transactionId]
	s.mu.RUnlock()

	if o == nil || o.ConfirmedAt.IsZero() {
		return StatusCreated, 0, 0
	}

	if o.Status == StatusCancelled {
		return StatusCancelled, 0, 0
	}

	elapsed := time.Since(o.ConfirmedAt).Seconds()
	maxPower := o.MaxPowerKW
	if maxPower == 0 {
		maxPower = 50
	}

	switch {
	case elapsed < 10:
		return StatusInitiated, 0, 0
	case elapsed < 120:
		// linearly ramp up energy and SOC during charging window
		fraction := (elapsed - 10) / 110.0
		energy := fraction * maxPower * (110.0 / 3600.0) // kWh
		soc := 20 + fraction*70                           // 20% → 90%
		return StatusCharging, round2(energy), round2(soc)
	default:
		energy := maxPower * (110.0 / 3600.0)
		return StatusCompleted, round2(energy), 90
	}
}

// Cancel marks an order as cancelled.
func (s *Store) Cancel(transactionId string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if o, ok := s.orders[transactionId]; ok {
		o.Status = StatusCancelled
	}
}

func round2(v float64) float64 {
	return float64(int(v*100)) / 100
}
