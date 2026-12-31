package gpio

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/dieklingel/doorpix/internal/eventbus"
	"github.com/warthog618/go-gpiocdev"
)

type ControllerProps struct {
	Chip         string
	Inputs       []int
	DebounceTime time.Duration
	EventBus     *eventbus.Bus
}

type Controller struct {
	chip         string
	inputs       []int
	debounceTime time.Duration
	lines        *gpiocdev.Lines
	eventbus     *eventbus.Bus
}

func NewController(props ControllerProps) *Controller {
	return &Controller{
		chip:         props.Chip,
		inputs:       props.Inputs,
		debounceTime: props.DebounceTime,
		eventbus:     props.EventBus,
	}
}

func (c *Controller) Listen() error {
	lines, err := gpiocdev.RequestLines(
		c.chip,
		c.inputs,
		gpiocdev.AsInput,
		gpiocdev.WithBothEdges,
		gpiocdev.WithPullDown,
		gpiocdev.WithDebounce(c.debounceTime),
		gpiocdev.WithEventHandler(c.OnGpioEvent),
	)

	if err != nil {
		return err
	}

	c.lines = lines
	return nil
}

func (c *Controller) OnGpioEvent(evt gpiocdev.LineEvent) {
	edge := "unknown"
	switch evt.Type {
	case gpiocdev.LineEventFallingEdge:
		edge = "falling"
	case gpiocdev.LineEventRisingEdge:
		edge = "rising"
	}

	err := c.eventbus.Emit(fmt.Sprintf("system/doorpix/gpio/%d/%s", evt.Offset, edge), InputChangedEvent{
		Edge:      edge,
		Pin:       evt.Offset,
		Chip:      c.chip,
		Timestamp: evt.Timestamp,
	})
	if err != nil {
		slog.Warn("gpio: failed to emit input changed event", "error", err)
	}
}

func (c *Controller) Shutdown(ctx context.Context) error {
	if c.lines != nil {
		err := c.lines.Close()
		if err != nil {
			return err
		}
	}

	return nil
}
