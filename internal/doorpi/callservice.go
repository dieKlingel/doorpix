package doorpi

import (
	"context"
	"log/slog"

	"github.com/dieklingel/doorpix/internal/oplog"
)

type CallService struct {
	done      chan struct{}
	userAgent UserAgent
	handler   *oplog.OplogHandler
	invites   <-chan oplog.Event
	messages  <-chan oplog.Event
}

func NewSipService(userAgent UserAgent) *CallService {
	return &CallService{
		done:      make(chan struct{}),
		userAgent: userAgent,
		handler:   oplog.NewHandler(),
	}
}

func (s *CallService) Start() error {
	s.handler.HandlerFunc("internal/doorpix/service/call/invite", s.handleInvite)
	s.handler.HandlerFunc("internal/doorpix/service/call/message", s.handleMessage)
	return nil
}

func (s *CallService) handleInvite(input oplog.Event) {
	slog.Debug("call invite: received new invite event", "event", input)
	event := &CallEvent{}

	err := oplog.UnmarshalEvent(input.Properties, event)
	if err != nil {
		slog.Error("call invite: cannot process event", "error", err.Error())
		return
	}

	_, err = s.userAgent.Invite(event.Uri)
	if err != nil {
		slog.Error("call invite: an error occoured inviting for a call", "error", err.Error())
	}
}

func (s *CallService) handleMessage(input oplog.Event) {
	slog.Debug("call message: received new message event", "event", input)
	event := &MessageEvent{}

	err := oplog.UnmarshalEvent(input.Properties, event)
	if err != nil {
		slog.Error("call message: cannot process event", "error", err.Error())
		return
	}

	err = s.userAgent.SendMessage(event.Uri, event.Body)
	if err != nil {
		slog.Error("call message: an error occoured sending a message", "error", err.Error(), "uri", event.Uri)
	}
}

func (s *CallService) Stop(ctx context.Context) error {
	s.handler.Shutdown()
	return nil
}
