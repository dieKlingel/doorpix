package eventemitter_test

import (
	"sync"
	"testing"

	"github.com/dieklingel/doorpix/internal/eventemitter"
	"github.com/stretchr/testify/assert"
)

func TestInMemoryEventEmitter_On(t *testing.T) {
	emitter := eventemitter.NewEventEmitter()
	channel := emitter.On("test")

	wg := sync.WaitGroup{}

	wg.Go(func() {
		event := <-channel
		assert.Equal(t, "test", event.Path)
	})

	emitter.Dispatch("test")
	wg.Wait()
}

func TestInMemoryEventEmitter_Off(t *testing.T) {
	emitter := eventemitter.NewEventEmitter()
	channel := emitter.On("test")

	removed := emitter.Off(channel)
	assert.True(t, removed)

	// Try to remove the same channel again
	removedAgain := emitter.Off(channel)
	assert.False(t, removedAgain)
}
