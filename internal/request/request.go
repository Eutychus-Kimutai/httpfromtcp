package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"

	"github.com/Eutychus-Kimutai/httpfromtcp/internal/headers"
)

type state int

const (
	requestStateInitialized state = iota
	requestStateParsingHeaders
	requestStateParsingBody
	requestStateDone
)

type Request struct {
	RequestLine RequestLine
	state       state
	Headers     headers.Header
	Body        []byte
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.state != requestStateDone {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}
		totalBytesParsed += n
		if n == 0 {
			break
		}
	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.state {
	case requestStateInitialized:
		req, reqlen, err := parseRequestLine(data)
		if err != nil {
			return reqlen, err
		}
		if reqlen == 0 {
			return 0, nil
		}
		r.RequestLine = *req
		r.state = requestStateParsingHeaders
		r.Headers = headers.NewHeaders()
		return reqlen, nil
	case requestStateParsingHeaders:
		n, finished, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil
		}
		if finished {
			r.state = requestStateParsingBody
		}
		return n, nil
	case requestStateParsingBody:
		h := r.Headers.Get("content-length")
		if h == "" {
			r.state = requestStateDone
			return 0, nil
		}
		hNum, err := strconv.Atoi(h)
		if err != nil {
			return 0, fmt.Errorf("Error converting content length: %+v", err)
		}
		r.Body = append(r.Body, data...)
		if len(r.Body) > hNum {
			return 0, fmt.Errorf("Invalid body format %+v", err)
		}
		if len(r.Body) == hNum {
			r.state = requestStateDone
			return len(data), nil
		}
		return len(data), nil

	case requestStateDone:
		return 0, errors.New("error: trying to read data in a done state")
	}
	return 0, errors.New("error: unknown state")
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, 8)
	req := Request{state: requestStateInitialized}
	readToIndex := 0
	for req.state != requestStateDone {
		if readToIndex == len(buf) {
			newBufCopy := make([]byte, len(buf)*2)
			copy(newBufCopy, buf[:readToIndex])
			buf = newBufCopy
		}
		r, err := reader.Read(buf[readToIndex:])
		if err != nil {
			if err == io.EOF {
				if req.state != requestStateDone {
					log.Printf("Unexpected EOF while parsing request")
					return &Request{}, errors.New("unexpected EOF while parsing request")
				}
				log.Print("End of file")
				break
			}
			req.state = requestStateDone
			return &Request{}, err
		}
		readToIndex += r
		n, err := req.parse(buf[:readToIndex])
		if err != nil {
			log.Printf("Error parsing data: %s", err)
			return &Request{}, err
		}

		copy(buf, buf[n:readToIndex])
		readToIndex -= n

	}
	return &req, nil
}

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	crlf := []byte("\r\n")
	index := bytes.Index(b, crlf)
	if index == -1 {
		return nil, 0, nil
	}

	reqLen := string(b[:index])
	str := strings.Split(reqLen, "\r\n")

	splitReq := strings.Split(str[0], " ")
	if len(splitReq) != 3 {
		return nil, 0, errors.New("Invalid request")
	}
	method := splitReq[0]
	for _, m := range method {
		if m < 'A' || m > 'Z' {
			return nil, 0, fmt.Errorf("Invalid method: %s", method)
		}
	}
	v := strings.Split(splitReq[2], "/")
	if len(v) != 2 {
		return nil, 0, errors.New("Invalid startline")
	}
	if v[0] != "HTTP" || v[1] != "1.1" {
		return nil, 0, errors.New("Unrecognized http version")
	}
	reqLine := RequestLine{
		HttpVersion:   v[1],
		RequestTarget: splitReq[1],
		Method:        method,
	}
	return &RequestLine{HttpVersion: reqLine.HttpVersion, RequestTarget: reqLine.RequestTarget, Method: reqLine.Method}, index + 2, nil
}
