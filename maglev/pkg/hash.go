package pkg

import (
	"hash/fnv"
)

// getHash generates a 64-bit unsigned integer from a string.
// We use FNV-1a here for simplicity, though Murmur3 is faster for production.
func getHash(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

// Generate the (offset, skip) pair for a backend name.
// Offset: Where the backend starts in the table.
// Skip: The 'jump' size when the preferred slot is full.
func (m *Maglev) getOffsetAndSkip(name string) (uint64, uint64) {
	h := getHash(name)

	// We split the 64-bit hash or use variations to get two values
	offset := h % m.m
	skip := (h % (m.m - 1)) + 1

	return offset, skip
}
