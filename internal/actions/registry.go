package actions

type Registry struct {
	handlerByType map[string]Handler
}

func NewRegistry() *Registry {
	return &Registry{
		handlerByType: make(map[string]Handler),
	}
}

func (r *Registry) Handler(action string, handler Handler) {
	r.handlerByType[action] = handler
}

func (r *Registry) GetHandler(action string) (Handler, bool) {
	handler, exists := r.handlerByType[action]
	return handler, exists
}
