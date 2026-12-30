package actions

import (
	"context"
	"fmt"
	"maps"
	"strconv"
	"strings"

	"github.com/dieklingel/doorpix/internal/eventbus"
)

type Runner struct {
	EventBus *eventbus.Bus
	Registry *Registry
}

func (r *Runner) Handle(event string, steps []Step) {
	_ = r.EventBus.Subscribe(event, func(channel string, event any) error {
		ctx := context.Background()

		for _, step := range steps {
			condition, err := render(step.If, step.Options)
			if err != nil {
				return err
			}
			condition = strings.TrimSpace(condition)

			skip := false
			if len(condition) != 0 {
				execute, err := strconv.ParseBool(condition)
				if err != nil {
					return err
				}

				skip = !execute
			}

			if skip {
				continue
			}

			handler, exists := r.Registry.GetHandler(step.Type)
			if !exists {
				return fmt.Errorf("no handler for the type '%s' exists", step.Type)
			}

			options := maps.Clone(step.Options)
			options["__event"] = event

			err = handler.Run(ctx, options)
			if err != nil {
				return err
			}
		}

		return nil
	})
}
