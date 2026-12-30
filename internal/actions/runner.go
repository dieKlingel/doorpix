package actions

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/dieklingel/doorpix/internal/eventbus"
)

type Runner struct {
	EventBus *eventbus.Bus
	Registry *Registry
}

func (r *Runner) Handle(c string, steps []Step) {
	_ = r.EventBus.Subscribe(c, func(channel string, event any) error {
		ctx := context.Background()

		vars := map[string]string{}

		for _, step := range steps {
			opts := map[string]any{}
			opts["Vars"] = vars
			opts["Event"] = event
			for key, value := range step.Options {
				opts[key] = value
			}

			condition, err := render(step.If, opts)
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

			outVars, err := handler.Run(ctx, opts)
			if err != nil {
				return err
			}

			for k, v := range outVars {
				vars[k] = v
			}
		}

		return nil
	})
}
