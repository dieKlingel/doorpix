package sip

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	cameradriver "github.com/dieklingel/doorpix/internal/api/sip/driver/camera"
	"github.com/dieklingel/doorpix/internal/eventbus"
	"github.com/dieklingel/go-pjproject/pjsua2"
)

type Account struct {
	delegate  pjsua2.Account
	calls     map[int]*Call
	whitelist []string
	eventbus  *eventbus.Bus
}

type AccountProps struct {
	Username  string
	Password  string
	Realm     string
	Domain    string
	Whitelist []string
	eventbus  *eventbus.Bus
}

func NewAccount(props AccountProps) (*Account, error) {
	acc := &Account{
		calls:     make(map[int]*Call),
		whitelist: props.Whitelist,
		eventbus:  props.eventbus,
	}

	username := props.Username
	realm := props.Realm
	domain := props.Domain
	password := props.Password

	if len(domain) == 0 {
		domain = realm
	}

	var err error = nil
	osThread.invoke(func() {
		delegate := pjsua2.NewDirectorAccount(acc)
		acc.delegate = delegate

		transport := pjsua2.NewTransportConfig()
		if res := pjsua2.EndpointInstance().TransportCreate(pjsua2.PJSIP_TRANSPORT_UDP, transport); res != 0 {
			err = fmt.Errorf("could not create transport of type tls")
			return
		}

		cfg := pjsua2.NewAccountConfig()
		cfg.GetSipConfig().GetProxies().Add(fmt.Sprintf("sip:%s;hide;transport=udp", domain))
		cfg.SetIdUri(fmt.Sprintf("sip:%s@%s", username, realm))
		cfg.GetRegConfig().SetRegistrarUri(fmt.Sprintf("sip:%s", domain))

		cfg.GetVideoConfig().SetDefaultCaptureDevice(-1)
		cfg.GetVideoConfig().SetAutoTransmitOutgoing(true)
		cfg.GetVideoConfig().SetAutoShowIncoming(false)
		cfg.GetMediaConfig().SetSrtpSecureSignaling(0)
		cfg.GetMediaConfig().SetSrtpUse(pjsua2.PJMEDIA_SRTP_OPTIONAL)

		cdevs := osThread.endpoint.VidDevManager().EnumDev2()
		for i := range cdevs.Size() {
			dev := cdevs.Get(int(i))
			slog.Info("account: camera capture device found", "name", dev.GetName(), "id", dev.GetId(), "driver", dev.GetDriver())

			if dev.GetDriver() == cameradriver.DRIVER_NAME {
				cfg.GetVideoConfig().SetDefaultCaptureDevice(dev.GetId())
				slog.Info("account: set default camera capture device", "name", dev.GetName(), "id", dev.GetId(), "driver", dev.GetDriver())
			}
		}

		cred := pjsua2.NewAuthCredInfo("digest", "*", username, 0, password)
		cfg.GetSipConfig().GetAuthCreds().Add(cred)

		acc.delegate.Create(cfg)
	})

	if err != nil {
		return nil, err
	}

	return acc, nil
}

func (acc *Account) OnIncomingCall(param pjsua2.OnIncomingCallParam) {
	id := param.GetCallId()

	call := NewCallFromId(acc, id)
	acc.calls[id] = call
	from := Uri(call.delegate.GetInfo().GetRemoteUri())
	to := Uri(call.delegate.GetInfo().GetLocalUri())
	isWhitelisted := slices.Contains(acc.whitelist, from)

	slog.Info("account: received incomming call", "callId", id, "from", from, "to", to, "whitelisted", isWhitelisted, "whitelist", acc.whitelist)
	acc.eventbus.Emit(fmt.Sprintf("system/doorpix/calls:incomming/%s", from), IncommingCallEvent{
		Id:   strconv.Itoa(id),
		To:   to,
		From: from,
	})

	op := pjsua2.NewCallOpParam()
	if isWhitelisted {
		op.SetStatusCode(pjsua2.PJSIP_SC_OK)
		call.delegate.Answer(op)

		acc.eventbus.Emit(fmt.Sprintf("system/doorpix/calls:answer/%s", from), IncommingCallAnsweredEvent{
			Id:   strconv.Itoa(id),
			To:   to,
			From: from,
		})
	} else {
		op.SetStatusCode(pjsua2.PJSIP_SC_DECLINE)
		call.delegate.Answer(op)

		acc.eventbus.Emit(fmt.Sprintf("system/doorpix/call:decline/%s", from), IncommingCallDeclinedEvent{
			Id:   strconv.Itoa(id),
			To:   to,
			From: from,
		})
	}
}

func (acc *Account) OnRegStarted(arg2 pjsua2.OnRegStartedParam) {
	slog.Info("account: registration started", "renew", arg2.GetRenew())
}

func (acc *Account) OnRegState(param pjsua2.OnRegStateParam) {
	status := param.GetStatus()
	reason := param.GetReason()
	code := param.GetCode()

	slog.Info("account: registration state changed", "status", status, "reason", reason, "code", code)
	acc.eventbus.Emit("system/doorpix/sip/account/state", RegistrationStateChangedEvent{
		Status: status,
		Reason: reason,
		Code:   int(code),
	})
}

func (acc *Account) OnIncomingSubscribe(arg2 pjsua2.OnIncomingSubscribeParam) {

}

func (acc *Account) OnInstantMessage(param pjsua2.OnInstantMessageParam) {
	from := param.GetFromUri()
	to := param.GetToUri()
	contentType := param.GetContentType()
	body := param.GetMsgBody()

	slog.Info("account: received instant message", "from", from, "to", to, "contentType", contentType, "body", body)
}

func (acc *Account) OnInstantMessageStatus(arg2 pjsua2.OnInstantMessageStatusParam) {

}

func (acc *Account) OnSendRequest(arg2 pjsua2.OnSendRequestParam) {

}

func (acc *Account) OnTypingIndication(arg2 pjsua2.OnTypingIndicationParam) {

}

func (acc *Account) OnMwiInfo(arg2 pjsua2.OnMwiInfoParam) {

}
