package actions_test

import (
	"os"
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
					"cmd": "touch " + filepath,
				},
			},
		})

		err := bus.Emit(channel, nil)
		assert.NoError(t, err)
		assert.FileExists(t, filepath)
	})

	t.Run("skips step with false condition", func(t *testing.T) {
		filepath := t.TempDir() + "/test.txt"
		channel := uuid.NewString()

		runner.Handle(channel, []actions.Step{
			{
				Type: "shell",
				If:   "{{ ne .someValue \"1\" }}",
				Options: map[string]any{
					"someValue": "1",
					"cmd":       "touch " + filepath,
				},
			},
		})

		err := bus.Emit(channel, nil)
		assert.NoError(t, err)
		assert.NoFileExists(t, filepath)
	})

	t.Run("runs step with true condition", func(t *testing.T) {
		filepath := t.TempDir() + "/test.txt"
		channel := uuid.NewString()

		runner.Handle(channel, []actions.Step{
			{
				Type: "shell",
				If:   "{{ eq .someValue \"2\"  }}",
				Options: map[string]any{
					"someValue": "2",
					"cmd":       "touch " + filepath,
				},
			},
		})

		err := bus.Emit(channel, nil)
		assert.NoError(t, err)
		assert.FileExists(t, filepath)
	})

	t.Run("passes output onto the next steps options", func(t *testing.T) {
		filepath := t.TempDir() + "/test.txt"
		channel := uuid.NewString()

		runner.Handle(channel, []actions.Step{
			{
				Type: "shell",
				Options: map[string]any{
					"cmd": "echo 'TEST=123' >> $VARS",
				},
			},
			{
				Type: "shell",
				Options: map[string]any{
					"cmd": `echo "{{ .Vars.TEST }}" > ` + filepath,
				},
			},
		})

		err := bus.Emit(channel, nil)
		assert.NoError(t, err)
		assert.FileExists(t, filepath)

		content, err := os.ReadFile(filepath)
		assert.NoError(t, err)
		assert.Equal(t, "123\n", string(content))
	})
}
