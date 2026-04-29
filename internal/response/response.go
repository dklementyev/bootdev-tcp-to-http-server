package response

import (
	"fmt"
	"httpfromtcp/internal/headers"
	"io"
)

type StatusCode int
type WriteState int

type Writer struct {
	Writer io.Writer
	State  WriteState
}

const (
	Success             StatusCode = 200
	BadRequest          StatusCode = 400
	InternalServerError StatusCode = 500
)

const (
	Initialized      WriteState = iota //0
	StatusLineWroten                   //1
	HeadersWroten                      //2
	ChunksWroten                       //3
	Done                               //4
)

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.State != Initialized {
		return fmt.Errorf("You are trying to write in incorrect order.")
	}

	phrase := ""
	switch statusCode {
	case Success:
		phrase = "HTTP/1.1 200 OK\r\n"
	case BadRequest:
		phrase = "HTTP/1.1 400 Bad Request\r\n"
	case InternalServerError:
		phrase = "HTTP/1.1 500 Internal Server Error\r\n"
	default:
		return fmt.Errorf("wrong status code.")
	}

	w.Writer.Write([]byte(phrase))

	w.State = StatusLineWroten
	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()

	h["content-length"] = fmt.Sprintf("%d", contentLen)
	h["connection"] = "close"
	h["content-type"] = "text/plain"

	return h
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.State != StatusLineWroten {
		return fmt.Errorf("You are trying to write in incorrect order.")
	}

	for key, value := range headers {
		_, err := fmt.Fprintf(w.Writer, "%s: %s\r\n", key, value)
		if err != nil {
			return err
		}
	}
	_, err := w.Writer.Write([]byte("\r\n"))

	w.State = HeadersWroten
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.State != HeadersWroten {
		return 0, fmt.Errorf("You are trying to write in incorrect order.")
	}

	bytes, err := w.Writer.Write(p)

	if err != nil {
		return 0, fmt.Errorf("Error during writing body. ")
	}
	w.State = Done

	return bytes, nil
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	totalBytes := 0
	bytesEOL := []byte("\r\n")
	b := len(p)

	bytesInHex := fmt.Sprintf("%X\r\n", b)
	n, err := w.Writer.Write([]byte(bytesInHex))
	if err != nil {
		return totalBytes, err
	}
	totalBytes += n

	n, err = w.Writer.Write(p)
	if err != nil {
		return totalBytes, err
	}
	totalBytes += n

	n, err = w.Writer.Write(bytesEOL)
	if err != nil {
		return totalBytes, err
	}
	totalBytes += n

	return totalBytes, nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	totalBytesWritten := 0

	n, err := w.Writer.Write([]byte("0\r\n"))
	if err != nil {
		return totalBytesWritten, err
	}
	totalBytesWritten += n

	w.State = ChunksWroten
	return totalBytesWritten, nil
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	if w.State != ChunksWroten {
		return fmt.Errorf("You are trying to write in incorrect order")
	}

	for key, value := range h {
		_, err := fmt.Fprintf(w.Writer, "%s: %s\r\n", key, value)
		if err != nil {
			return err
		}
	}

	bytesEOL := []byte("\r\n")
	_, err := w.Writer.Write(bytesEOL)
	if err != nil {
		return err
	}
	w.State = Done
	return nil
}
