package gpio

import (
	"context"
	"fmt"
	"time"

	"github.com/dieklingel/doorpix/internal/oplog"
	"github.com/warthog618/go-gpiocdev"
)

type ServiceProps struct {
	Chip         string
	Inputs       []int
	DebounceTime time.Duration
}

type Service struct {
	chip         string
	inputs       []int
	debounceTime time.Duration
	lines        *gpiocdev.Lines
}

func NewService(props ServiceProps) *Service {
	return &Service{
		chip:         props.Chip,
		inputs:       props.Inputs,
		debounceTime: props.DebounceTime,
	}
}

func (c *Service) Start() error {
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

func (c *Service) OnGpioEvent(evt gpiocdev.LineEvent) {
	edge := "unknown"
	switch evt.Type {
	case gpiocdev.LineEventFallingEdge:
		edge = "falling"
	case gpiocdev.LineEventRisingEdge:
		edge = "rising"
	}

	oplog.Dispatch(
		fmt.Sprintf("system/doorpix/gpio/%d/%s", evt.Offset, edge),
		"edge", edge,
		"input", evt.Offset,
		"chip", c.chip,
		"timestamp", evt.Timestamp,
	)
}

func (c *Service) Stop(ctx context.Context) error {
	if c.lines != nil {
		err := c.lines.Close()
		if err != nil {
			return err
		}
	}

	return nil
}
