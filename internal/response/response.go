package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/Eutychus-Kimutai/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	OK                  StatusCode = 200
	BadRequest          StatusCode = 400
	InternalServerError StatusCode = 500
)

type Writer struct {
	w io.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

func (w *Writer) WriteStatusLine(StatusCode StatusCode) error {
	switch StatusCode {
	case OK:
		_, err := w.w.Write([]byte("HTTP/1.1 200 OK\r\n"))
		if err != nil {
			return fmt.Errorf("Error writing status: %s", err)
		}
	case BadRequest:
		_, err := w.w.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		if err != nil {
			return fmt.Errorf("Error writing status: %s", err)
		}
	case InternalServerError:
		_, err := w.w.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
		if err != nil {
			return fmt.Errorf("Error writing status: %s", err)
		}
	default:
		_, err := w.w.Write([]byte("HTTP/1.1 500 "))
		if err != nil {
			return fmt.Errorf("Error writing status: %s", err)
		}
	}
	return nil
}
func (w *Writer) WriteHeaders(headers headers.Header) error {
	for key, val := range headers {
		_, err := w.w.Write([]byte(fmt.Sprintf("%s:%s\r\n", key, val)))
		if err != nil {
			return fmt.Errorf("Error writing header: %s:%s", key, val)
		}
	}
	_, err := w.w.Write([]byte("\r\n"))
	if err != nil {
		return fmt.Errorf("Error writing header-body separator: %s", err)
	}
	return nil
}

func (w *Writer) WriteBody(body []byte) (int, error) {
	n, err := w.w.Write(body)
	if err != nil {
		return n, fmt.Errorf("Error writing body: %s", err)
	}
	return n, nil
}

func GetDefaultHeaders(contentLen int) headers.Header {
	lenStr := strconv.Itoa(contentLen)
	return headers.Header{
		"Content-Length": lenStr,
		"Connection":     "close",
		"Content-Type":   "text/html",
	}
}

func (w *Writer) WriteChunkedBody(p []byte) error {
	// Write the chunk size in hexadecimal followed by CRLF
	chunkSize := strconv.FormatInt(int64(len(p)), 16)
	_, err := w.w.Write([]byte(chunkSize + "\r\n"))
	if err != nil {
		return fmt.Errorf("Error writing chunk size: %s", err)
	}

	// Write the chunk data followed by CRLF
	_, err = w.w.Write(p)
	if err != nil {
		return fmt.Errorf("Error writing chunk data: %s", err)
	}
	_, err = w.w.Write([]byte("\r\n"))
	if err != nil {
		return fmt.Errorf("Error writing chunk data separator: %s", err)
	}
	return nil
}

func (w *Writer) WriteChunkedBodyDone(trailers headers.Header) error {
	_, err := w.w.Write([]byte("0\r\n"))
	if err != nil {
		return fmt.Errorf("Error writing final chunk size: %s", err)
	}
	for key, val := range trailers {
		_, err := w.w.Write([]byte(fmt.Sprintf("%s: %s\r\n", key, val)))
		if err != nil {
			return fmt.Errorf("Error writing trailer: %s:%s", key, val)
		}
	}
	_, err = w.w.Write([]byte("\r\n"))
	if err != nil {
		return fmt.Errorf("Error writing chunked body terminator: %s", err)
	}
	return nil
}
