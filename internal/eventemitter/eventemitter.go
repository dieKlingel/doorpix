package eventemitter

type EventHandlerToken string

type EventHandler func(Event)

type EventEmitter interface {
	Dispatch(path string, args ...any) (Event, error)
	DispatchProperties(path string, properties map[string]any) (Event, error)
	Events() []Event
	On(path string, handler EventHandler) EventHandlerToken
	Off(token EventHandlerToken) bool
}
