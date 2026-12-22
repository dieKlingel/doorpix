package eventbus_test

import (
	"testing"

	"github.com/dieklingel/doorpix/internal/eventbus"
	"github.com/stretchr/testify/assert"
)

func TestBusEmit(t *testing.T) {

	t.Run("subscribes to wildcard pattern", func(t *testing.T) {
		bus := eventbus.NewBus()

		s1CallCounter := 0
		_ = bus.Subscribe("test/1", func(s string, a any) error {
			s1CallCounter++
			return nil
		})

		s2CallCounter := 0
		_ = bus.Subscribe("test/*", func(s string, a any) error {
			s2CallCounter++
			return nil
		})

		err := bus.Emit("test/1", nil)
		assert.NoError(t, err)

		err = bus.Emit("test/2", nil)
		assert.NoError(t, err)

		assert.Equal(t, 1, s1CallCounter)
		assert.Equal(t, 2, s2CallCounter)
	})

	t.Run("handler is no longer invoked after unsubscribe", func(t *testing.T) {
		bus := eventbus.NewBus()

		counter := 0
		s := bus.Subscribe("test", func(s string, a any) error {
			counter++
			return nil
		})

		err := bus.Emit("test", nil)
		assert.NoError(t, err)

		bus.Unsubscribe(s)

		err = bus.Emit("test", nil)
		assert.NoError(t, err)

		assert.Equal(t, 1, counter)
	})

	t.Run("emit new event from within event handler", func(t *testing.T) {
		bus := eventbus.NewBus()

		counter := 0
		bus.Subscribe("test-1", func(s string, a any) error {
			counter++
			bus.Emit("test-2", nil)
			return nil
		})
		bus.Subscribe("test-2", func(s string, a any) error {
			counter++
			return nil
		})

		err := bus.Emit("test-1", nil)
		assert.NoError(t, err)

		assert.Equal(t, 2, counter)
	})
}
