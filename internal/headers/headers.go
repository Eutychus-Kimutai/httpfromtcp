package headers

import (
	"bytes"
	"errors"
	"strings"
	"unicode"
)

type Header map[string]string

func (h Header) Get(key string) string {
	v, ok := h[key]
	if !ok {
		return ""
	}
	return v
}

func (h Header) Set(key, value string) {
	h[key] = value
}

var CRLF = "\r\n"

func (h Header) Parse(data []byte) (n int, done bool, err error) {
	index := bytes.Index(data, []byte(CRLF))
	if index == -1 {
		return 0, false, nil
	}
	if index == 0 {
		return 2, true, nil
	}
	line := bytes.SplitN(data[:index], []byte(":"), 2)
	if len(line) != 2 {
		return 0, false, errors.New("Invalid header format")
	}
	key := strings.ToLower(string(line[0]))
	if key != strings.TrimRight(key, " ") {
		return 0, false, errors.New("Invalid header name")
	}
	value := bytes.TrimSpace(line[1])
	key = strings.TrimSpace(key)

	if !validChars([]byte(key)) {
		return 0, false, errors.New("Invalid header character found")
	}
	for _, k := range key {
		if unicode.IsSymbol(k) {
			return 0, false, errors.New("Invalid header")
		}
	}
	k := strings.ToLower(key)
	existing, ok := h[k]
	if ok {

		h[k] = existing + ", " + string(value)
	} else {
		h[k] = string(value)
	}

	return index + len(CRLF), false, nil
}

func validChars(data []byte) bool {
	for _, c := range data {
		if !(c >= 'A' && c <= 'Z' ||
			c >= 'a' && c <= 'z' ||
			c >= '0' && c <= '9' ||
			c == '-') {
			return false
		}
	}
	return true
}

func NewHeaders() Header {
	return Header{}
}
