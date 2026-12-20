package actions

import "context"

type HandlerOptions = map[string]any

type Handler interface {
	Run(context.Context, HandlerOptions) error
}
