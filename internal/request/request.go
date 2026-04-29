package request

import (
	"bytes"
	"errors"
	"fmt"
	"httpfromtcp/internal/headers"
	"io"
	"strconv"
	"strings"
)

type State int

const bufferSize int = 8

const (
	initialized    State = iota // 0
	done                        // 1
	parsingHeaders              // 2
	parsingBody                 // 3
)

type Request struct {
	RequestLine RequestLine     `json:"request_line"`
	Headers     headers.Headers `json:"headers"`
	Body        []byte          `json:"body"`
	State       State           `json:"state"`
}

type RequestLine struct {
	HttpVersion   string `json:"http_version"`
	RequestTarget string `json:"request_target"`
	Method        string `json:"method"`
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buffer := make([]byte, bufferSize)

	readToBuffer := 0

	request := Request{
		State:   initialized,
		Headers: headers.NewHeaders(),
	}
	for {

		if request.State == done {
			return &request, nil
		}

		if len(buffer) == readToBuffer {
			newBuf := make([]byte, len(buffer)*2)
			copy(newBuf, buffer)
			buffer = newBuf
		}

		bytesCount, err := reader.Read(buffer[readToBuffer:])

		if errors.Is(err, io.EOF) {
			if request.State != done {
				return nil, fmt.Errorf("...")
			}
			return &request, nil
		}

		if err != nil {
			return nil, err
		}

		readToBuffer += bytesCount
		n, err := request.parse(buffer[:readToBuffer])

		if err != nil {
			return nil, err
		}

		newBuffer := make([]byte, len(buffer), cap(buffer))

		copy(newBuffer, buffer[n:])

		buffer = newBuffer

		readToBuffer -= n
	}
}

func parseRequestLine(data []byte) (RequestLine, int, error) {
	eolBytes := []byte("\r\n")
	eolPosition := bytes.Index(data, eolBytes)
	if eolPosition == -1 {
		return RequestLine{}, 0, nil
	}
	bytesPassed := eolPosition + len(eolBytes)

	line := string(data[:eolPosition])
	requestLineParts := strings.Split(line, " ")

	if len(requestLineParts) != 3 {
		return RequestLine{}, 0, fmt.Errorf("Request line is mailformed")
	}

	method := requestLineParts[0]

	for _, char := range method {
		if char < 'A' || char > 'Z' {
			return RequestLine{}, 0, fmt.Errorf("Wrong method.")
		}
	}
	path := requestLineParts[1]
	httpLine := requestLineParts[2]

	httpVersion, err := parseHttpVersion(httpLine)

	if err != nil {
		return RequestLine{}, 0, err
	}

	return RequestLine{
		Method:        method,
		RequestTarget: path,
		HttpVersion:   httpVersion,
	}, bytesPassed, nil

}

func parseHttpVersion(httpLine string) (string, error) {
	httpLineParts := strings.Split(httpLine, "/")

	if len(httpLineParts) != 2 || httpLineParts[0] != "HTTP" {
		return "", fmt.Errorf("Http version part is mailformed.")
	}

	if httpLineParts[1] != "1.1" {
		return "", fmt.Errorf("We only supporting HTTP version is 1.1")
	}

	return httpLineParts[1], nil
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.State != done {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}

		if n == 0 {
			break
		}
		totalBytesParsed += n
	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.State {
	case done:
		return 0, fmt.Errorf("error: trying to read data in a done state")

	case initialized:
		{
			line, bytes, err := parseRequestLine(data)

			if err != nil {
				return 0, err
			}

			if bytes == 0 {
				return 0, nil
			}
			r.RequestLine = line
			r.State = parsingHeaders
			return bytes, nil
		}
	case parsingHeaders:
		{
			bytes, isDone, err := r.Headers.Parse(data)

			if err != nil {
				return 0, fmt.Errorf("error: while parsing headers")
			}

			if isDone {
				r.State = parsingBody

				return bytes, nil
			}

			return bytes, nil
		}
	case parsingBody:
		{
			contentLength := r.Headers.Get("content-length")
			if contentLength == "" {
				r.State = done
				return len(data), nil
			}
			contentLengthInt, err := strconv.Atoi(contentLength)

			if err != nil {
				return 0, fmt.Errorf("error: incorrect content-length value")
			}

			n := len(data)
			remaining := contentLengthInt - len(r.Body)
			if n > remaining {
				n = remaining
			}
			r.Body = append(r.Body, data[:n]...)

			if len(r.Body) == contentLengthInt {
				r.State = done
				return len(data), nil
			}

			if len(r.Body) > contentLengthInt {
				return 0, fmt.Errorf("error: len of real content is greater then content-length value")
			}
			return n, nil
		}
	default:
		return 0, fmt.Errorf("error: unknown state")
	}
}
