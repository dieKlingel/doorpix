package oplog

import (
	"sync"

	"github.com/dieklingel/doorpix/internal/eventemitter"
)

type OplogHandler struct {
	emitter  eventemitter.EventEmitter
	listners []eventemitter.EventHandlerToken
	mutex    sync.Mutex
}

func (h *OplogHandler) HandlerFunc(topic string, handler func(Event)) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	token := h.emitter.On(topic, handler)
	h.listners = append(h.listners, token)
}

func (h *OplogHandler) Shutdown() {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	for _, listner := range h.listners {
		h.emitter.Off(listner)
	}
}
