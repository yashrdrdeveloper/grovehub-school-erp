package helpers

import (
	"context"
	"errors"
	"sync"

	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
)

var ErrCleanupClosed = errors.New("cleanup registration is closed")

type CleanupFunc func(context.Context) error

// Cleanup is the single owner of resources acquired during application build.
// Entries run in reverse order. A failure stops the stack so dependencies of a
// resource that failed to close remain available until process exit.
type Cleanup struct {
	mu        sync.Mutex
	callbacks []CleanupFunc
	state     uint8
	done      chan struct{}
	err       error
}

func (c *Cleanup) AddContext(fn CleanupFunc) error {
	if fn == nil {
		return errors.New("cleanup callback required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != 0 {
		return ErrCleanupClosed
	}
	c.callbacks = append(c.callbacks, fn)
	return nil
}

func (c *Cleanup) CloseContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("cleanup context required")
	}
	c.mu.Lock()
	if c.state == 0 {
		c.state = 1
		c.done = make(chan struct{})
		callbacks := append([]CleanupFunc(nil), c.callbacks...)
		go c.close(callbacks)
	}
	done := c.done
	c.mu.Unlock()
	select {
	case <-done:
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Cleanup) close(callbacks []CleanupFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), bootstrapconstants.ApplicationShutdownTimeout)
	defer cancel()
	var err error
	for i := len(callbacks) - 1; i >= 0; i-- {
		if ctx.Err() != nil {
			err = errors.Join(err, ctx.Err())
			break
		}
		if callbackErr := callbacks[i](ctx); callbackErr != nil {
			err = errors.Join(err, callbackErr)
			break
		}
	}
	c.mu.Lock()
	c.err = err
	c.state = 2
	close(c.done)
	c.mu.Unlock()
}
