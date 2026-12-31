package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"time"

	"github.com/dieklingel/doorpix/internal/actions"
	"github.com/dieklingel/doorpix/internal/api/http"
	"github.com/dieklingel/doorpix/internal/api/sip"
	"github.com/dieklingel/doorpix/internal/config"
	"github.com/dieklingel/doorpix/internal/eventbus"
	"github.com/dieklingel/doorpix/internal/gpio"
	"github.com/dieklingel/doorpix/internal/media/camera"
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

	// starting with drop=true, can block the pipeline which requires async=false on the sink. Because each sink opens
	// the valve on start, the valve should be drop=true on the start
	gstdriver := must(camera.NewGstDriver(fmt.Sprintf(`
		%s ! tee name=tee
			tee. ! queue ! valve drop=true name=valve-http-camera ! jpegenc ! appsink async=false name=appsink-http-camera
			tee. ! queue ! valve drop=true name=valve-sip-camera ! videoscale ! videoconvert ! video/x-raw,format=I420,width=720,height=480 ! appsink async=false name=appsink-sip-camera
		`,
		cfg.Camera.Device,
	)))

	bus := eventbus.NewBus()

	useragent := sip.NewUserAgent(sip.UserAgentProps{
		Username:  cfg.Sip.Username,
		Password:  cfg.Sip.Password,
		Realm:     cfg.Sip.Realm,
		Domain:    cfg.Sip.Server,
		Whitelist: cfg.Sip.Whitelist,
		Webcam:    must(camera.NewDevice("sip-camera", gstdriver)),
		EventBus:  bus,
	})

	httpserver := http.NewServer(http.ServerProps{
		Port:      cfg.Http.Port,
		EventBus:  bus,
		Camera:    must(camera.NewDevice("http-camera", gstdriver)),
		UserAgent: useragent,
		Username:  string(cfg.Http.Auth.Username),
		Password:  string(cfg.Http.Auth.Password),
	})

	gpiocontroller := gpio.NewController(gpio.ControllerProps{
		Chip:         cfg.Gpio.Chip,
		Inputs:       cfg.Gpio.Inputs,
		DebounceTime: cfg.Gpio.DebounceTime,
		EventBus:     bus,
	})

	registry := actions.NewRegistry()
	registry.Handler("shell", &actions.Shell{})
	registry.Handler("invite", &actions.Invite{UserAgent: useragent})
	registry.Handler("message", &actions.Message{UserAgent: useragent})

	runner := &actions.Runner{
		EventBus: bus,
		Registry: registry,
	}

	for _, eventhandler := range cfg.Events {
		steps := []actions.Step{}
		for _, s := range eventhandler.Steps {
			steps = append(steps, actions.Step{
				Type:    s.Type,
				If:      s.If,
				Options: s.Properties,
			})
		}

		runner.Handle(eventhandler.Event, steps)
	}

	if cfg.Sip.Enabled {
		err := useragent.Listen()
		if err != nil {
			panic(err.Error())
		}
	}

	if cfg.Http.Enabled {
		err := httpserver.Listen()
		if err != nil {
			panic(err.Error())
		}
	}

	if cfg.Gpio.Enabled {
		err := gpiocontroller.Listen()
		if err != nil {
			panic(err.Error())
		}
	}

	slog.Info("doorpix.running")
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	err = httpserver.Shutdown(ctx)
	if err != nil {
		panic(err.Error())
	}

	err = useragent.Shutdown(ctx)
	if err != nil {
		panic(err.Error())
	}

	err = gpiocontroller.Shutdown(ctx)
	if err != nil {
		panic(err.Error())
	}
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}

	return value
}
