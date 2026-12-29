package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"

	"github.com/dieklingel/doorpix/internal/api/sip"
)

type CreateEventRequest struct {
	Channel    string         `json:"channel"`
	Properties map[string]any `json:"properties"`
}

func (s *Server) createEvent(w http.ResponseWriter, r *http.Request) {
	var body CreateEventRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slog.DebugContext(r.Context(), "http: create event", "channel", body.Channel, "properties", body.Properties)

	properties := maps.Clone(body.Properties)
	if properties == nil {
		properties = map[string]any{}
	}

	properties["__source"] = "http"

	err = s.eventbus.Emit(body.Channel, properties)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, sip.ErrNotReady) {
			status = http.StatusServiceUnavailable
		}

		http.Error(w, err.Error(), status)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
