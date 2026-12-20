package actions

import (
	"context"
	"fmt"
	"maps"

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
			handler, exists := r.Registry.GetHandler(step.Type)
			if !exists {
				return fmt.Errorf("no handler for the type '%s' exists", step.Type)
			}

			options := maps.Clone(step.Options)
			options["__event"] = event

			err := handler.Run(ctx, options)
			if err != nil {
				return err
			}
		}

		return nil
	})
}
