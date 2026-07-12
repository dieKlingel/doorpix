package eventemitter_test

import (
	"testing"

	"github.com/dieklingel/doorpix/internal/eventemitter"
	"github.com/stretchr/testify/assert"
)

func TestInMemoryEventEmitter_On(t *testing.T) {
	emitter := eventemitter.NewEventEmitter()
	success := false
	token := emitter.On("test", func(e eventemitter.Event) {
		success = true
	})

	emitter.Dispatch("test")
	emitter.Off(token)

	assert.True(t, success)
}

func TestInMemoryEventEmitter_Off(t *testing.T) {
	emitter := eventemitter.NewEventEmitter()
	channel := emitter.On("test", func(e eventemitter.Event) {})

	removed := emitter.Off(channel)
	assert.True(t, removed)

	// Try to remove the same channel again
	removedAgain := emitter.Off(channel)
	assert.False(t, removedAgain)
}
