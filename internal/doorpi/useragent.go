package doorpi

import "github.com/dieklingel/doorpix/internal/api/sip"

type UserAgent interface {
	Invite(uri string) (*sip.CallInfo, error)
	SendMessage(uri string, body string) error
}
