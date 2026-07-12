package app

import "context"

type Endpoint interface {
	Listen() error
	Shutdown(ctx context.Context) error
}
