package sip

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/dieklingel/go-pjproject/pjsua2"
)

type Call struct {
	account  *Account
	delegate pjsua2.Call
}

func NewCall(acc *Account) *Call {
	call := &Call{
		account: acc,
	}

	osThread.invoke(func() {
		delegate := pjsua2.NewDirectorCall(call, acc.delegate)
		call.delegate = delegate
	})

	return call
}

func NewCallFromId(acc *Account, id int) *Call {
	slog.Debug("sip: create new call from id", "id", id)

	call := &Call{
		account: acc,
	}

	osThread.invoke(func() {
		delegate := pjsua2.NewDirectorCall(call, acc.delegate, id)
		call.delegate = delegate
	})

	return call
}

func (c *Call) OnCallState(param pjsua2.OnCallStateParam) {
	info := c.delegate.GetInfo()
	id := info.GetId()
	state := info.GetState()
	stateText := info.GetStateText()
	remote := Uri(info.GetRemoteUri())

	slog.Debug("sip: call state changed", "id", id, "state", state, "text", stateText, "remote", remote)

	c.account.eventbus.Emit(fmt.Sprintf("system/doorpix/calls/%d/state", id), CallStateChangedEvent{
		Id:        strconv.Itoa(id),
		State:     int(state),
		StateText: stateText,
		Remote:    remote,
	})

	switch state {
	case pjsua2.PJSIP_INV_STATE_DISCONNECTED:
		delete(c.account.calls, info.GetId())
	}
}

func (c *Call) OnCallMediaState(arg2 pjsua2.OnCallMediaStateParam) {
	info := c.delegate.GetInfo()
	id := info.GetId()
	remote := Uri(info.GetRemoteUri())

	slog.Debug("sip: call media state changed", "id", id, "remote", remote)

	// from: https://github.com/pjsip/pjproject/blob/f8f0a26c79520a662edc93df4c61c8dcf0973d22/pjsip-apps/src/pygui/call.py#L54
	mediaInfos := c.delegate.GetInfo().GetMedia()
	for i := 0; i < int(mediaInfos.Size()); i++ {
		mediaInfo := mediaInfos.Get(i)
		dir := MediaDir(mediaInfo.GetDir())
		status := CallMediaStatus(mediaInfo.GetStatus())
		mediaType := MediaType(mediaInfo.GetXtype())

		slog.Debug("call: media info found", "index", mediaInfo.GetIndex(), "status", status.String(), "direction", dir.String(), "type", mediaType.String())

		switch mediaType {
		case MediaType(pjsua2.PJMEDIA_TYPE_AUDIO):
			if status == CallMediaStatus(pjsua2.PJSUA_CALL_MEDIA_ACTIVE) || status == CallMediaStatus(pjsua2.PJSUA_CALL_MEDIA_REMOTE_HOLD) {
				audioMedia := c.delegate.GetAudioMedia(i)
				osThread.endpoint.AudDevManager().GetCaptureDevMedia().StartTransmit(audioMedia)
				audioMedia.StartTransmit(osThread.endpoint.AudDevManager().GetPlaybackDevMedia())
			}
		case MediaType(pjsua2.PJMEDIA_TYPE_VIDEO):
			// TODO: unsure if we nedd todo anything for video, as autoTransmitOutgoing is used
		}
	}
}

func (c *Call) OnStreamPreCreate(arg2 pjsua2.OnStreamPreCreateParam) {}
func (c *Call) OnStreamCreated(arg2 pjsua2.OnStreamCreatedParam)     {}
func (c *Call) OnStreamDestroyed(arg2 pjsua2.OnStreamDestroyedParam) {}
func (c *Call) OnCallRxReinvite(arg2 pjsua2.OnCallRxReinviteParam)   {}

func (c *Call) Info() *CallInfo {
	var callInfo CallInfo
	osThread.invoke(func() {
		info := c.delegate.GetInfo()
		callInfo = CallInfo{
			Id:        info.GetId(),
			RemoteUri: info.GetRemoteUri(),
			State:     info.GetStateText(),
		}
	})

	return &callInfo
}
