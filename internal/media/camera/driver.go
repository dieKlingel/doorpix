package camera

import (
	"github.com/go-gst/go-gst/gst/app"
)

type Driver interface {
	Name() string
	Start(name string) error
	Stop(name string) error
	GetAppSinkByName(name string) (*app.Sink, error)
}
