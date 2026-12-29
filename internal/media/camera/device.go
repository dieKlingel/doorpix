package camera

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/go-gst/go-gst/gst"
	"github.com/go-gst/go-gst/gst/app"
)

type Device struct {
	name   string
	driver Driver

	sessions map[string]*session
	mutex    sync.Mutex
}

func NewDevice(name string, driver Driver) (*Device, error) {
	device := &Device{
		name:     name,
		driver:   driver,
		sessions: make(map[string]*session),
	}

	slog.Debug("camera: create new device", "name", name, "driver", driver.Name())

	appsink, err := driver.GetAppSinkByName(name)
	if err != nil {
		return nil, err
	}

	appsink.SetCallbacks(&app.SinkCallbacks{
		NewSampleFunc: device.onNewSample,
	})

	return device, nil
}

func (w *Device) Start() (Stream, error) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	sessionName := getName("session")
	slog.Debug("camera: start new stream", "name", sessionName)

	if _, exists := w.sessions[sessionName]; exists {
		err := fmt.Errorf("duplicate key error")
		return nil, err
	}

	err := w.driver.Start(w.name)
	if err != nil {
		return nil, err
	}

	session := &session{
		name:   sessionName,
		device: w,
		frame:  make(chan []byte),
	}
	w.sessions[sessionName] = session

	return session, nil
}

func (w *Device) stop(session *session) error {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	slog.Debug("camera: stopping camera stream", "name", session.name, "device", w.name)
	delete(w.sessions, session.name)

	if len(w.sessions) > 0 {
		slog.Debug("camera: the camera is kept active, because there are remaining streams", "name", session.name, "device", w.name, "remaining-streams", len(w.sessions))
		return nil
	}

	err := w.driver.Stop(w.name)
	if err != nil {
		return err
	}

	return nil
}

func (w *Device) onNewSample(sink *app.Sink) gst.FlowReturn {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	sample := sink.PullSample()
	if sample == nil {
		return gst.FlowEOS
	}

	// Retrieve the buffer from the sample
	buffer := sample.GetBuffer()
	if buffer == nil {
		return gst.FlowError
	}

	buffer.Map(gst.MapRead)
	frame := buffer.Bytes()
	defer buffer.Unmap()

	for _, session := range w.sessions {
		select {
		case session.frame <- frame:
		default:
		}
	}

	return gst.FlowOK
}
