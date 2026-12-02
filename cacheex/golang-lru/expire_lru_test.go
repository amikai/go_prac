package golanglru

import (
	"testing"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/stretchr/testify/assert"
)

func TestExpirableLru(t *testing.T) {
	c := expirable.NewLRU[string, string](16, nil, 0)

	evicited := c.Add("key", "value")
	assert.False(t, evicited)

	got, ok := c.Get("key")
	assert.True(t, ok)
	assert.Equal(t, "value", got)
}

func TestExpirableLruExpire(t *testing.T) {
	c := expirable.NewLRU[string, string](16, nil, 50*time.Millisecond)

	evicited := c.Add("key", "value")
	assert.False(t, evicited)

	// before expiration
	got, ok := c.Get("key")
	assert.True(t, ok)
	assert.Equal(t, "value", got)

	time.Sleep(100 * time.Millisecond)

	// after expiration
	_, ok = c.Get("key")
	assert.False(t, ok)
}
