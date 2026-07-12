package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"time"

	"github.com/dieklingel/doorpix/internal/api/http"
	"github.com/dieklingel/doorpix/internal/api/sip"
	"github.com/dieklingel/doorpix/internal/config"
	"github.com/dieklingel/doorpix/internal/doorpi"
	"github.com/dieklingel/doorpix/internal/doorpi/gpio"
	"github.com/dieklingel/doorpix/internal/doorpi/shell"
	"github.com/dieklingel/doorpix/internal/media/camera"
	"github.com/dieklingel/doorpix/internal/oplog"
)

type App struct {
	services  []Service
	endpoints []Endpoint
}

func New(cfg *config.Config) *App {
	services := make([]Service, 0, 6)
	endpoints := make([]Endpoint, 0)

	cameraDriver := must(camera.NewGstDriver(fmt.Sprintf(`
		%s ! tee name=tee
			tee. ! queue ! valve name=valve-http-camera ! jpegenc ! appsink name=appsink-http-camera
			tee. ! queue ! valve name=valve-sip-camera ! videoscale ! videoconvert ! video/x-raw,format=I420,width=720,height=480 ! appsink name=appsink-sip-camera
		`,
		cfg.Camera.Device,
	)))

	oplog.Default().SetWriter(&oplog.FileWriter{
		File: "logs/.doorpix.oplog.jsonl",
	})

	var userAgent *sip.UserAgent = nil
	if cfg.SIP.Enabled {
		props := sip.UserAgentProps{
			Username:  cfg.SIP.Username,
			Password:  cfg.SIP.Password,
			Realm:     cfg.SIP.Realm,
			Domain:    cfg.SIP.Server,
			Webcam:    must(camera.NewWebcam("sip-camera", cameraDriver)),
			Whitelist: cfg.SIP.Whitelist,
		}

		slog.Debug("server: create sip user agent", "username", props.Username, "realm", props.Realm, "domain", props.Domain, "whitelist", props.Whitelist)
		userAgent = sip.NewUserAgent(props)
		endpoints = append(endpoints, userAgent)
	}

	if cfg.HTTP.Enabled {
		props := http.ServerProps{
			Webcam:    must(camera.NewWebcam("http-camera", cameraDriver)),
			UserAgent: userAgent,
			Port:      &cfg.HTTP.Port,
		}

		slog.Debug("server: create http server", "port", cfg.HTTP.Port)
		endpoints = append(endpoints, http.NewServer(props))
	}

	if cfg.GPIO.Enabled {
		props := gpio.ServiceProps{
			Chip:         cfg.GPIO.Chip,
			Inputs:       cfg.GPIO.Inputs,
			DebounceTime: cfg.GPIO.DebounceTime,
		}

		slog.Debug("server: create gpio controller", "chip", props.Chip, "debounce-time", props.DebounceTime, "inputs", props.Inputs)
		services = append(services, gpio.NewService(props))
	}

	if userAgent != nil {
		services = append(services, doorpi.NewSipService(userAgent))
	}
	services = append(services, shell.NewShellService())
	services = append(services, doorpi.NewEventMuxer(cfg.Events))

	return &App{
		services:  services,
		endpoints: endpoints,
	}
}

func (s *App) Exec() {
	// Startup
	slog.Info("app server: starting up doorpix")
	oplog.Dispatch("system/doorpix/lifecycle/booting", "lifecycle", "booting")

	for _, service := range s.services {
		err := service.Start()
		if err != nil {
			slog.Error("start service failed", "error", err.Error())
			return
		}
	}

	for _, endpoint := range s.endpoints {
		err := endpoint.Listen()
		if err != nil {
			slog.Error("start endpoint failed", "error", err.Error())
			return
		}
	}

	oplog.Dispatch("system/doorpix/lifecycle/booted", "lifecycle", "booted")

	// Catch Signal
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c

	// Shutdown
	slog.Info("app server: shutting down doorpix")
	oplog.Dispatch("system/doorpix/lifecycle/stopping", "lifecycle", "stopping")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()

	for _, endpoint := range s.endpoints {
		err := endpoint.Shutdown(ctx)
		if err != nil {
			slog.Warn("shutdown endpoint failed", "error", err.Error())
		}
	}

	for _, service := range s.services {
		err := service.Stop(ctx)
		if err != nil {
			slog.Warn("stop service failed", "error", err.Error())
		}
	}

	oplog.Dispatch("system/doorpix/lifecycle/shutdown", "lifecycle", "shutdown")
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}

	return value
}
