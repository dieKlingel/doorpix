package cpim

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"errors"
	"io"
	"net/textproto"
	"strconv"
	"strings"
)

func DecodeString(data string) (*Message, error) {
	return Decode(strings.NewReader(data))
}

func Decode(r io.Reader) (*Message, error) {
	decoder := Decoder{}
	return decoder.Decode(r)
}

type Decoder struct{}

func (p *Decoder) Decode(r io.Reader) (*Message, error) {
	imReader := bufio.NewReader(r)

	_, err := readLine(imReader) // MESSAGE line
	if err != nil {
		return nil, err
	}

	imHeaders, err := readHeaderSection(imReader)
	if err != nil {
		return nil, err
	}

	if imHeaders.Get("Content-Type") != "message/cpim" {
		return nil, ErrNotACpimMessage
	}

	imBody, err := readRemaining(imReader)
	if err != nil {
		return nil, err
	}

	imContentLength, err := strconv.Atoi(imHeaders.Get("Content-Length"))
	if err != nil {
		return nil, err
	}

	if imContentLength != len(imBody) {
		return nil, ErrContentLengthDoesNotMatch
	}

	if imHeaders.Get("Content-Encoding") == "deflate" {
		decompressedImBody, err := decompress(imBody)
		if err != nil {
			return nil, err
		}

		imBody = decompressedImBody
	}

	cpimReader := bufio.NewReader(strings.NewReader(imBody))
	cpimHeaders, err := readHeaderSection(cpimReader)
	if err != nil {
		return nil, err
	}

	cpimMetadata, err := readHeaderSection(cpimReader)
	if err != nil {
		return nil, err
	}

	cpimBody, err := readRemaining(cpimReader)
	if err != nil {
		return nil, err
	}

	cpimContentLength, err := strconv.Atoi(cpimMetadata.Get("Content-Length"))
	if err != nil {
		return nil, err
	}

	if cpimContentLength != len(cpimBody) {
		return nil, ErrContentLengthDoesNotMatch
	}

	return &Message{
		Headers:  cpimHeaders,
		Metadata: cpimMetadata,
		Body:     cpimBody,
	}, nil
}

func readHeaderSection(reader *bufio.Reader) (Header, error) {
	headers := Header{}
	for {
		line, err := readLine(reader)
		if err != nil {
			return nil, err
		}

		if line == "" {
			// end of header section
			break
		}

		key, value := readHeader(line)
		headers.Add(key, value)
	}

	return headers, nil
}

func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	line = strings.TrimSuffix(line, "\r\n")
	return line, nil
}

func readRemaining(reader *bufio.Reader) (string, error) {
	builder := strings.Builder{}
	for {
		line, err := reader.ReadString('\n')
		if _, err := builder.WriteString(line); err != nil {
			return "", err
		}

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return "", err
		}
	}

	return builder.String(), nil
}

func readHeader(line string) (string, string) {
	parts := strings.SplitN(line, ": ", 2)

	key := textproto.CanonicalMIMEHeaderKey(parts[0])
	value := ""
	if len(parts) == 2 {
		value = parts[1]
	}

	return key, value
}

func decompress(data string) (string, error) {
	r, err := zlib.NewReader(bytes.NewReader([]byte(data)))
	if err != nil {
		return "", err
	}
	defer r.Close()

	decompressed, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}

	return string(decompressed), nil
}
