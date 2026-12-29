package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/dieklingel/doorpix/internal/api/sip"
)

type CreateCallRequest struct {
	Uri string `json:"uri"`
}

func (s *Server) getAllSipCalls(w http.ResponseWriter, r *http.Request) {
	slog.DebugContext(r.Context(), "http: get all sip calls")
	calls := s.useragent.Calls()

	w.Header().Set(HeaderContentType, ContentTypeApplicationJson)
	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(calls)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) getSipCallById(w http.ResponseWriter, r *http.Request) {
	id, err := getIntQueryVar("id", r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slog.DebugContext(r.Context(), "http: get sip call by id", "id", id)
	call := s.useragent.CallById(id)

	w.Header().Set(HeaderContentType, ContentTypeApplicationJson)
	if call == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(call)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) hangupSipCall(w http.ResponseWriter, r *http.Request) {
	id, err := getIntQueryVar("id", r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slog.DebugContext(r.Context(), "http: hangup sip call", "id", id)
	s.useragent.Hangup(id)

	w.Header().Set(HeaderContentType, ContentTypeApplicationJson)
	w.WriteHeader(http.StatusGone)
}

func (s *Server) getSipAccount(w http.ResponseWriter, r *http.Request) {
	payload := any(struct{}{})
	info := s.useragent.AccountInfo()
	slog.DebugContext(r.Context(), "http: get sip account")

	if info != nil {
		payload = info
	}

	w.Header().Set(HeaderContentType, ContentTypeApplicationJson)
	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) createSipCall(w http.ResponseWriter, r *http.Request) {
	var body CreateCallRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slog.DebugContext(r.Context(), "http: create sip call", "uri", body.Uri)
	call, err := s.useragent.Invite(body.Uri)
	if err != nil {
		if errors.Is(err, sip.ErrInvalidUri) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else if errors.Is(err, sip.ErrNotReady) {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

		return
	}

	w.Header().Set(HeaderContentType, ContentTypeApplicationJson)
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(call)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
