package doorpi

import (
	"context"

	"github.com/dieklingel/doorpix/internal/config"
	"github.com/dieklingel/doorpix/internal/oplog"
)

// The EventMuxer takes the event config as input and listens on the events. If a event is reached, for each
// step a new event is created and dispatched.
type EventMuxer struct {
	events  []config.EventHandler
	handler *oplog.OplogHandler
}

func NewEventMuxer(events []config.EventHandler) *EventMuxer {
	m := &EventMuxer{
		events:  events,
		handler: oplog.NewHandler(),
	}

	return m
}

func (m *EventMuxer) Start() error {
	for _, event := range m.events {
		m.handler.HandlerFunc(event.Event, m.createEventHandler(event.Steps))
	}

	return nil
}

func (m *EventMuxer) createEventHandler(steps []config.Step) func(oplog.Event) {
	return func(input oplog.Event) {
		for _, step := range steps {
			topic, exists := config.ServiceType[step.Type]
			if !exists {
				return
			}

			args := make([]any, 0, len(step.Properties)*2+4)
			args = append(args, "parentId", input.Id, "source", "config")

			for key, value := range step.Properties {
				args = append(args, key, value)
			}

			oplog.Dispatch(topic, args...)
		}
	}
}

func (m *EventMuxer) Stop(ctx context.Context) error {
	m.handler.Shutdown()
	return nil
}
