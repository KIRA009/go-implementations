package pkg

import (
	"sync/atomic"
)

// LoadBalancer wraps the Maglev table to allow thread-safe updates
type LoadBalancer struct {
	current atomic.Pointer[Maglev]
}

func NewLoadBalancer(backends []string, weights []int, m uint64) (*LoadBalancer, error) {
	mag, err := New(backends, weights, m)
	if err != nil {
		return nil, err
	}

	lb := &LoadBalancer{}
	lb.current.Store(mag)
	return lb, nil
}

// Get is now high-performance and lock-free
func (lb *LoadBalancer) Get(key string) string {
	// Atomically load the pointer to the current table
	return lb.current.Load().Get(key)
}

// Update rebuilds the table and swaps it into place atomically
func (lb *LoadBalancer) Update(backends []string, weights []int, m uint64) error {
	newMag, err := New(backends, weights, m)
	if err != nil {
		return err
	}

	// The swap is a single CPU instruction.
	// Existing 'Get' calls finish using the old table,
	// new 'Get' calls immediately start using the new one.
	lb.current.Store(newMag)
	return nil
}
