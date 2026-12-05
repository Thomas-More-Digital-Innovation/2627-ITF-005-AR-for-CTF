package api

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func newTestLimiter() (*WindowLimiter, *fakeClock) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	return NewWindowLimiter(3, time.Minute, clock.Now), clock
}

func TestWindowLimiter(t *testing.T) {
	t.Run("denies after the limit with the time until a slot frees", func(t *testing.T) {
		limiter, clock := newTestLimiter()
		for range 3 {
			_, ok := limiter.Allow("a")
			assert.True(t, ok)
			clock.now = clock.now.Add(10 * time.Second)
		}
		retry, ok := limiter.Allow("a")
		assert.False(t, ok)
		assert.Equal(t, 30*time.Second, retry)
	})

	t.Run("a denied attempt is not recorded", func(t *testing.T) {
		limiter, clock := newTestLimiter()
		for range 3 {
			limiter.Allow("a")
		}
		clock.now = clock.now.Add(30 * time.Second)
		limiter.Allow("a")
		clock.now = clock.now.Add(30 * time.Second)
		_, ok := limiter.Allow("a")
		assert.True(t, ok)
	})

	t.Run("window slides", func(t *testing.T) {
		limiter, clock := newTestLimiter()
		for range 3 {
			limiter.Allow("a")
		}
		clock.now = clock.now.Add(time.Minute)
		_, ok := limiter.Allow("a")
		assert.True(t, ok)
	})

	t.Run("devices are independent", func(t *testing.T) {
		limiter, _ := newTestLimiter()
		for range 3 {
			limiter.Allow("a")
		}
		_, ok := limiter.Allow("b")
		assert.True(t, ok)
	})

	t.Run("sweep drops idle devices", func(t *testing.T) {
		limiter, clock := newTestLimiter()
		limiter.Allow("a")
		limiter.Allow("b")
		clock.now = clock.now.Add(2 * time.Minute)
		limiter.Allow("c")
		assert.Len(t, limiter.hits, 1)
	})
}
