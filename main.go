package main

import (
	"io"

	"github.com/Eutychus-Kimutai/httpfromtcp/internal/request"
)

type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

// Read reads up to len(p) or numbytesPerRead bytes from the string call
// its usefuk for simulating reading a variable number of bytes per chunk from a network connection
func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}
	endIndex := cr.pos + cr.numBytesPerRead
	if endIndex > len(cr.data) {
		endIndex = len(cr.data)
	}
	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos += n
	return n, nil
}
func main() {
	reader := &chunkReader{
		data:            "GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 1,
	}
	r, err := request.RequestFromReader(reader)
	if err != nil {
		panic(err)
	}
	println(r.RequestLine.Method)
	println(r.RequestLine.RequestTarget)
	println(r.RequestLine.HttpVersion)
	for k, v := range r.Headers {
		println(k + ": " + v)
	}
}
