package cpim

import (
	"net/textproto"
)

type Header = textproto.MIMEHeader

type Message struct {
	Headers  Header
	Metadata Header
	Body     string
}

func (m *Message) ContentType() string {
	return m.Metadata.Get("Content-Type")
}
