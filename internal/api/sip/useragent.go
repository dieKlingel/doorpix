package sip

import (
	"context"
	"errors"
	"log/slog"

	cameradriver "github.com/dieklingel/doorpix/internal/api/sip/driver/camera"
	"github.com/dieklingel/doorpix/internal/eventbus"
	"github.com/dieklingel/go-pjproject/pjsua2"
)

type UserAgentProps struct {
	Username  string
	Password  string
	Realm     string
	Domain    string
	Webcam    cameradriver.Webcam
	Whitelist []string
	EventBus  *eventbus.Bus
}

type UserAgent struct {
	props   UserAgentProps
	account *Account
}

// Only one UserAgent should be created at all
func NewUserAgent(props UserAgentProps) *UserAgent {
	return &UserAgent{
		props: props,
	}
}

func (ua *UserAgent) Listen() error {
	go osThread.run()

	success := false
	osThread.invoke(func() {
		success = osThread.endpoint.LibIsThreadRegistered()
	})

	if !success {
		return NativeThreadError
	}

	osThread.invoke(func() {
		transport := pjsua2.NewTransportConfig()
		_ = osThread.endpoint.TransportCreate(pjsua2.PJSIP_TRANSPORT_TCP, transport)
		_ = osThread.endpoint.TransportCreate(pjsua2.PJSIP_TRANSPORT_TCP6, transport)
		_ = osThread.endpoint.TransportCreate(pjsua2.PJSIP_TRANSPORT_UDP, transport)
		_ = osThread.endpoint.TransportCreate(pjsua2.PJSIP_TRANSPORT_UDP6, transport)

		osThread.endpoint.LibStart()
	})

	var err error
	osThread.invoke(func() {
		err = cameradriver.Register("Internal", ua.props.Webcam)
	})
	if err != nil {
		return err
	}

	acc, err := NewAccount(AccountProps{
		Username:  ua.props.Username,
		Password:  ua.props.Password,
		Realm:     ua.props.Realm,
		Domain:    ua.props.Domain,
		Whitelist: ua.props.Whitelist,
		eventbus:  ua.props.EventBus,
	})

	ua.account = acc
	return err
}

func (ua *UserAgent) AccountInfo() *AccountInfo {
	if ua.account == nil {
		return nil
	}

	var accountInfo pjsua2.AccountInfo
	osThread.invoke(func() {
		accountInfo = ua.account.delegate.GetInfo()
	})

	return &AccountInfo{
		Uri:        accountInfo.GetUri(),
		IsActive:   accountInfo.GetRegIsActive(),
		StatusText: accountInfo.GetRegStatusText(),
	}
}

func (ua *UserAgent) Calls() []CallInfo {
	if ua.account == nil {
		return make([]CallInfo, 0)
	}

	var callInfos []CallInfo = make([]CallInfo, 0, len(ua.account.calls))
	for _, call := range ua.account.calls {
		info := call.Info()
		callInfos = append(callInfos, *info)
	}

	return callInfos
}

func (ua *UserAgent) Invite(uri string) (*CallInfo, error) {
	if ua.account == nil {
		return nil, ErrNotReady
	}

	var err error
	osThread.invoke(func() {
		if osThread.endpoint.UtilVerifySipUri(uri) != 0 {
			err = errors.Join(ErrInvalidUri, errors.New(uri))
		}
	})
	if err != nil {
		return nil, err
	}

	call := NewCall(ua.account)

	osThread.invoke(func() {
		op := pjsua2.NewCallOpParam()
		op.GetOpt().SetVideoCount(1)
		op.GetOpt().SetAudioCount(1)

		call.delegate.MakeCall(uri, op)
		// has to be after MakeCall, before MakeCall the id is unknown and is -1
		id := call.delegate.GetId()
		ua.account.calls[id] = call
	})

	info := call.Info()
	return info, nil
}

func (ua *UserAgent) CallById(id int) *CallInfo {
	call, exists := ua.account.calls[id]
	slog.Info("call-by-id", "id", id, "exists", exists)
	if !exists {
		return nil
	}

	return call.Info()
}

func (ua *UserAgent) Hangup(id int) {
	call, exists := ua.account.calls[id]
	if !exists {
		return
	}

	delete(call.account.calls, id)

	osThread.invoke(func() {
		op := pjsua2.NewCallOpParam()
		call.delegate.Hangup(op)
	})
}

func (ua *UserAgent) SendMessage(uri string, contentType string, body string) error {
	if ua.account == nil {
		return ErrNotReady
	}

	osThread.invoke(func() {
		cfg := pjsua2.NewBuddyConfig()
		cfg.SetUri(uri)

		buddy := pjsua2.NewBuddy()
		buddy.Create(ua.account.delegate, cfg)

		param := pjsua2.NewSendInstantMessageParam()
		if contentType != "" {
			// default is text/plain if not set otherwise
			param.SetContentType(contentType)
		}

		param.SetContent(body)
		buddy.SendInstantMessage(param)

		pjsua2.DeleteBuddy(buddy)
		pjsua2.DeleteBuddyConfig(cfg)
		pjsua2.DeleteSendInstantMessageParam(param)
	})

	return nil
}

func (ua *UserAgent) Shutdown(ctx context.Context) error {
	if osThread.endpoint == nil {
		// no endpoint was create, nothing to shutdown
		return nil
	}

	finished := make(chan struct{})

	go osThread.invoke(func() {
		osThread.endpoint.LibDestroy()
		finished <- struct{}{}
		close(finished)
	})

	select {
	case <-finished:
		osThread.done <- struct{}{}
		return nil
	case <-ctx.Done():
		return UserAgentShutdownError
	}
}
