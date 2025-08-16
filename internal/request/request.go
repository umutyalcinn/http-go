package request

import (
	"bytes"
	"errors"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion string
	RequestTarget string
	Method string
}

func RequestFromReader(reader io.Reader) (*Request, error) {

	data, err := io.ReadAll(reader)

	if err != nil {
		return nil, err
	}

	i := bytes.IndexAny(data, "\r\n")

	if i == -1 {
		return nil, errors.New("Request has no \\r\\n sequence!")
	}

	data = data[:i]

	str := string(data)

	data_parts := strings.Split(str, " ")

	if len(data_parts) != 3 {
		return nil, errors.New("Invalid number of request line parts!")
	}

	method := data_parts[0]

	if method != "GET" && method != "POST" && method != "PUT" {
		return nil, errors.New("Invalid method")
	}

	requestTarget := data_parts[1]

	httpVersion := data_parts[2]

	httpVersion = strings.TrimPrefix(httpVersion, "HTTP/")

	if httpVersion != "1.1" {
		return nil, errors.New("Unsupported http version!")
	}

	request := Request {
		RequestLine {
			Method: method,
			HttpVersion: httpVersion,
			RequestTarget: requestTarget,
		},
	}

	return &request, nil
}
