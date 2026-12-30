package cpim_test

import (
	"strings"
	"testing"

	"github.com/dieklingel/doorpix/internal/api/sip/cpim"
	"github.com/stretchr/testify/assert"
)

func TestParser_Parse(t *testing.T) {
	t.Run("should parse plain message", func(t *testing.T) {
		raw := "MESSAGE sip:koifresh@46.182.137.170:24198;ob SIP/2.0\r\n" +
			"Via: SIP/2.0/UDP sip11.linphone.org;rport;branch=z9hG4bK.Zc253XZjX82Ht3HtHv2preF0FF\r\n" +
			"Via: SIP/2.0/TLS [2a00:79c0:adc:7cfd:644b:c69:4f77:965f]:64094;branch=z9hG4bK.qLj3A4D9k;rport=64094\r\n" +
			"Max-Forwards: 69\r\n" +
			"From: <sip:kai123@sip.linphone.org>;tag=oNhJnT87C\r\n" +
			"To: <sip:koifresh@sip.linphone.org>\r\n" +
			"Call-ID: 9DbrlDfiWX\r\n" +
			"CSeq: 20 MESSAGE\r\n" +
			"Date: Tue, 29 Dec 2026 22:32:05 GMT\r\n" +
			"User-Agent: LinphoneiOS/6.2.5 (iPhone) LinphoneSDK/5.5.46\r\n" +
			"Supported: replaces, outbound, gruu, path, record-aware\r\n" +
			"Content-Type: message/cpim\r\n" +
			"Content-Length: 309\r\n" +
			"\r\n" +
			"From: <sip:kai123@sip.linphone.org>\r\n" +
			"To: <sip:koifresh@sip.linphone.org>\r\n" +
			"DateTime: 2026-12-29T22:32:05Z\r\n" +
			"NS: imdn <urn:ietf:params:imdn>\r\n" +
			"imdn.Message-ID: LzQvCsSTreHa\r\n" +
			"imdn.Disposition-Notification: positive-delivery, negative-delivery, display\r\n" +
			"\r\n" +
			"Content-Type: text/plain\r\n" +
			"Content-Length: 11\r\n" +
			"\r\n" +
			"Hello World"

		parser := cpim.Decoder{}
		msg, err := parser.Decode(strings.NewReader(raw))
		assert.NoError(t, err)
		assert.Equal(t, "imdn <urn:ietf:params:imdn>", msg.Headers.Get("NS"))
		assert.Equal(t, "text/plain", msg.Metadata.Get("Content-Type"))
		assert.Equal(t, "11", msg.Metadata.Get("Content-Length"))
		assert.Equal(t, "Hello World", msg.Body)
	})

	t.Run("should parse compressed sip message", func(t *testing.T) {
		raw := "MESSAGE sip:koifresh@46.182.137.170:24198;ob SIP/2.0\r\n" +
			"Via: SIP/2.0/UDP sip11.linphone.org;rport;branch=z9hG4bK.BH0SX85Z78S70UQU4yjQB8c2KB\r\n" +
			"Via: SIP/2.0/TLS [2a00:79c0:adc:7cfd:644b:c69:4f77:965f]:64094;branch=z9hG4bK.kgEwuT5CB;rport=64094\r\n" +
			"Max-Forwards: 69\r\n" +
			"From: <sip:kai123@sip.linphone.org>;tag=goqSd4oki\r\n" +
			"To: <sip:koifresh@sip.linphone.org>\r\n" +
			"Call-ID: IOCVTg2Zbf\r\n" +
			"CSeq: 20 MESSAGE\r\n" +
			"Expires: 0\r\n" +
			"Date: Tue, 29 Dec 2026 22:31:59 GMT\r\n" +
			"Priority: non-urgent\r\n" +
			"User-Agent: LinphoneiOS/6.2.5 (iPhone) LinphoneSDK/5.5.46\r\n" +
			"Supported: replaces, outbound, gruu, path, record-aware\r\n" +
			"Content-Type: message/cpim\r\n" +
			"Content-Encoding: deflate\r\n" +
			"Content-Length: 257\r\n" +
			"\r\n" +
			"x\x9cm\x90Ok\xc30\f\xc5\xef\x81|\a\xe3\xeb\xc8?\x97u\xadq\xdcAGO;f\x97\xddL\xaa&b\x89ll\xaft\xdf~\xeeJX\a\xbb=IO?\x9et\xf0v\x96L\x05t\xf2\xc3`#V\xcfI\x96\x13\x92\x1b-Ai\xfd\xa0\U000ecccb\xc5\xe2\xc9C\x18\xff3\xbd\x98\b\x1d\xce \x99\xa8źhD!\xb6\x9d\x10r\xd5\xc8\xc7\xed{\x9e\xe5\xd9\xdeR\x04\x8aE\xf7\xe5\x92\xcb87ao\"Z\xaap.0\xf4vv6 \r\x0f\x97y\xfau\xbf\x02\rq\xbcR\x9f\xae\x10\xb5KSv\x06\x1f\xd2b˛\xb2\xe6\f\xa8\xb7Ǵ\xd8\xf2\xb7\xeePl8\v\xd1\xd0\xd1L)\\\xcb\xc9r\xb6\xd3\n\xc3~\xe1\xb3D\xa0\xd0\xf2OO\x12!\x9e\xa43\xde\xccA\xa6\xb6\xa4 \xff\x86\xe1Z%Z\x04m\xfa\x88gPխR\xfd-^L\xb7\xe8\b\x97X\xb9\xc9 \xa9꾯<\xfc\xbcK\xafkU-ZUwQ\xf47臃\xea"

		decoder := cpim.Decoder{}
		msg, err := decoder.Decode(strings.NewReader(raw))
		assert.NoError(t, err)
		assert.Equal(t, "application/im-iscomposing+xml", msg.Metadata.Get("Content-Type"))
		assert.Equal(t, "207", msg.Metadata.Get("Content-Length"))
		assert.Equal(t, "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"no\" ?><isComposing xmlns=\"urn:ietf:params:xml:ns:im-iscomposing\"><state>active</state><contenttype>text/plain</contenttype><refresh>60</refresh></isComposing>", msg.Body)
	})
}
