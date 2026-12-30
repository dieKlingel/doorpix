package actions

import (
	"context"
	"log/slog"

	"github.com/dieklingel/doorpix/internal/api/sip"
)

type InviteOptions struct {
	Uri string `json:"uri"`
}

type Invite struct {
	UserAgent *sip.UserAgent
}

func (c *Invite) Run(ctx context.Context, options HandlerOptions) (Vars, error) {
	inviteOptions := &InviteOptions{}
	err := unmarshal(options, inviteOptions)
	if err != nil {
		return nil, err
	}

	slog.DebugContext(ctx, "actions.sip-invite.run", "to", inviteOptions.Uri)

	_, err = c.UserAgent.Invite(inviteOptions.Uri)
	if err != nil {
		return nil, err
	}

	return Vars{}, nil
}

type MessageOptions struct {
	To          string `json:"to"`
	ContentType string `json:"contentType"`
	Content     string `json:"content"`
}

type Message struct {
	UserAgent *sip.UserAgent
}

func (m *Message) Run(ctx context.Context, options HandlerOptions) (Vars, error) {
	messageOptions := &MessageOptions{}
	err := unmarshal(options, messageOptions)
	if err != nil {
		return nil, err
	}

	to, err := render(messageOptions.To, options)
	if err != nil {
		return nil, err
	}

	contentType, err := render(messageOptions.ContentType, options)
	if err != nil {
		return nil, err
	}

	content, err := render(messageOptions.Content, options)
	if err != nil {
		return nil, err
	}

	slog.DebugContext(ctx, "actions: send sip message", "to", to)
	err = m.UserAgent.SendMessage(to, contentType, content)
	if err != nil {
		return nil, err
	}

	return Vars{}, nil
}
