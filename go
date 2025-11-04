package eventaggregator

import (
	"sync"
)

// SafeCounter demonstrates safe incrementing of a counter with concurrency
type SafeCounter struct {
	mu    sync.Mutex
	value int
}

// NewSafeCounter initializes and returns a SafeCounter
func NewSafeCounter() *SafeCounter {
	return &SafeCounter{}
}

// Increment safely increments the counter value
func (c *SafeCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

// Value safely retrieves the current counter value
func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

