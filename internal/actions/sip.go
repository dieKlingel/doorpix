package actions

import (
	"context"
	"log/slog"

	"github.com/dieklingel/doorpix/internal/api/sip"
)

type InviteOptions struct {
	To string `json:"to"`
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

	slog.DebugContext(ctx, "actions.sip-invite.run", "to", inviteOptions.To)

	_, err = c.UserAgent.Invite(inviteOptions.To)
	if err != nil {
		return err
	}

	return nil
}
