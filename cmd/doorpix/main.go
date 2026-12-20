package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"

	"github.com/dieklingel/doorpix/internal/actions"
	"github.com/dieklingel/doorpix/internal/api/http"
	"github.com/dieklingel/doorpix/internal/config"
	"github.com/dieklingel/doorpix/internal/eventbus"
)

func main() {
	cfg, err := config.NewBuilder().
		AddConfigFile("doorpix.yaml").
		AddConfigFile("~/doorpix.yaml").
		Build()

	if err != nil {
		slog.Error("failed to build config", "error", err)
		os.Exit(1)
	}

	slog.SetLogLoggerLevel(slog.LevelDebug)

	bus := eventbus.NewBus()
	httpserver := http.NewServer(http.ServerProps{
		Port: cfg.Http.Port,
	})

	registry := actions.NewRegistry()
	registry.Handler("shell", &actions.Shell{})

	runner := &actions.Runner{
		EventBus: bus,
		Registry: registry,
	}

	for _, eventhandler := range cfg.Events {
		steps := []actions.Step{}
		for _, s := range eventhandler.Steps {
			steps = append(steps, actions.Step{
				Type:    s.Type,
				Options: s.Properties,
			})
		}

		runner.Handle(eventhandler.Event, steps)
	}

	if cfg.Http.Enabled {
		err := httpserver.Listen()
		if err != nil {
			panic(err.Error())
		}
	}

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c

	ctx := context.Background()
	err = httpserver.Shutdown(ctx)
	if err != nil {
		panic(err.Error())
	}
}
