package http

import (
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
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

	slog.DebugContext(r.Context(), "http.event.create", "channel", body.Channel, "properties", body.Properties)

	properties := maps.Clone(body.Properties)
	if properties == nil {
		properties = map[string]any{}
	}

	properties["__source"] = "http"

	err = s.eventbus.Emit(body.Channel, properties)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
