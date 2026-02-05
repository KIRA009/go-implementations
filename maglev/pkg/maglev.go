package pkg

import (
	"errors"
)

type Maglev struct {
	m           uint64     // Size of the lookup table (should be prime)
	n           int        // Number of backends
	lookupTable []int      // The actual table: index -> backend index
	backends    []string   // The names/IDs of our backends
	weights     []int      // Added: weights for each backend
	permutation [][]uint64 // Added: permutation[backend_index][slot_preference]
}

// New creates a new Maglev instance.
// We initialize the lookupTable with -1 to indicate empty slots.
func New(backends []string, weights []int, m uint64) (*Maglev, error) {
	if len(backends) == 0 {
		return nil, errors.New("at least one backend is required")
	}

	if len(backends) != len(weights) {
		return nil, errors.New("backends and weights must have the same length")
	}

	inst := &Maglev{
		m:           m,
		n:           len(backends),
		lookupTable: make([]int, m),
		backends:    backends,
		weights:     weights,
	}

	inst.generatePermutations()
	inst.populate()

	return inst, nil
}

func (m *Maglev) generatePermutations() {
	m.permutation = make([][]uint64, m.n)

	for i := 0; i < m.n; i++ {
		offset, skip := m.getOffsetAndSkip(m.backends[i])
		m.permutation[i] = make([]uint64, m.m)

		for j := uint64(0); j < m.m; j++ {
			// This implements the formula: (offset + j * skip) mod M
			m.permutation[i][j] = (offset + j*skip) % m.m
		}
	}
}

func (m *Maglev) populate() {
	next := make([]int, m.n)
	for i := uint64(0); i < m.m; i++ {
		m.lookupTable[i] = -1
	}

	for filled := uint64(0); filled < m.m; {
		for i := 0; i < m.n; i++ {
			// Instead of taking 1 slot, take 'weight' slots
			// We use a small inner loop for the weight of backend i
			for w := 0; w < m.weights[i]; w++ {
				c := m.permutation[i][next[i]]
				for m.lookupTable[c] != -1 {
					next[i]++
					c = m.permutation[i][next[i]]
				}

				m.lookupTable[c] = i
				next[i]++
				filled++

				if filled == m.m {
					return // Table full
				}
			}
		}
	}
}

// Get takes a key (e.g., "192.168.1.1:5050"), hashes it,
// and returns the assigned backend ID.
func (m *Maglev) Get(key string) string {
	h := getHash(key)
	idx := h % m.m
	backendIdx := m.lookupTable[idx]
	return m.backends[backendIdx]
}
