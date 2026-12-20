package actions_test

import (
	"testing"

	"github.com/dieklingel/doorpix/internal/actions"
	"github.com/dieklingel/doorpix/internal/eventbus"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestRunnerHandle(t *testing.T) {
	bus := eventbus.NewBus()
	registry := actions.NewRegistry()
	registry.Handler("shell", &actions.Shell{})

	runner := actions.Runner{
		EventBus: bus,
		Registry: registry,
	}

	t.Run("executes shell action", func(t *testing.T) {
		filepath := t.TempDir() + "/test.txt"
		channel := uuid.NewString()

		runner.Handle(channel, []actions.Step{
			{
				Type: "shell",
				Options: map[string]any{
					"cmds": "touch " + filepath,
				},
			},
		})

		err := bus.Emit(channel, nil)
		assert.NoError(t, err)
		assert.FileExists(t, filepath)
	})
}
