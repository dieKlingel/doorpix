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

func (c *Invite) Run(ctx context.Context, options HandlerOptions) error {
	inviteOptions := &InviteOptions{}
	err := unmarshal(options, inviteOptions)
	if err != nil {
		return err
	}

	slog.DebugContext(ctx, "actions.sip-invite.run", "to", inviteOptions.Uri)

	_, err = c.UserAgent.Invite(inviteOptions.Uri)
	if err != nil {
		return err
	}

	return nil
}

type MessageOptions struct {
	To      string `json:"to"`
	Content string `json:"content"`
}

type Message struct {
	UserAgent *sip.UserAgent
}

func (m *Message) Run(ctx context.Context, options HandlerOptions) error {
	messageOptions := &MessageOptions{}
	err := unmarshal(options, messageOptions)
	if err != nil {
		return err
	}

	slog.DebugContext(ctx, "actions.sip-message.run", "to", messageOptions.To)

	err = m.UserAgent.SendMessage(messageOptions.To, messageOptions.Content)
	if err != nil {
		return err
	}

	return nil
}
