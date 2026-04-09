package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/Eutychus-Kimutai/httpfromtcp/internal/headers"
	"github.com/Eutychus-Kimutai/httpfromtcp/internal/request"
	"github.com/Eutychus-Kimutai/httpfromtcp/internal/response"
	"github.com/Eutychus-Kimutai/httpfromtcp/internal/server"
)

const port = 42069

func handler(w *response.Writer, req *request.Request) {
	if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/html") {
		proxyHandler(w, req)
		return
	} else if req.RequestLine.RequestTarget == "/video" {
		videoHandler(w, req)
		return
	}
	handler400(w, req)
}

func handler400(w *response.Writer, req *request.Request) {

	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		w.WriteStatusLine(400)
		w.WriteHeaders(headers.Header{"Content-Type": "text/html"})
		w.WriteBody([]byte("<html><head><title>400 Bad Request</title></head><body><h1>Bad Request</h1><p>Your request honestly kinda sucked.</p></body></html>\n"))

	case "/myproblem":
		w.WriteStatusLine(500)
		w.WriteHeaders(headers.Header{"Content-Type": "text/html"})
		w.WriteBody([]byte("<html><head><title>500 Internal Server Error</title></head><body><h1>Internal Server Error</h1><p>Okay, you know what? This one is on me.</p></body></html>\n"))
	default:
		w.WriteStatusLine(200)
		w.WriteHeaders(headers.Header{"Content-Type": "text/html"})
		w.WriteBody([]byte("<html><head><title>200 OK</title></head><body><h1>Success!</h1><p>Your request was an absolute banger.</p></body></html>\n"))
	}
}

func proxyHandler(w *response.Writer, req *request.Request) {
	target := "https://httpbin.org/html" + strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/html")
	resp, err := http.Get(target)
	if err != nil {
		w.WriteStatusLine(500)
		w.WriteHeaders(headers.Header{"Content-Type": "text/html"})
		w.WriteBody([]byte("<html><head><title>500 Internal Server Error</title></head><body><h1>Internal Server Error</h1><p>Failed to fetch from httpbin.</p></body></html>\n"))
		return
	}

	defer resp.Body.Close()
	b := make([]byte, 1024)
	w.WriteStatusLine(response.OK)
	h := response.GetDefaultHeaders(0)
	h.Set("Transfer-Encoding", "chunked")
	h.Set("Trailer", "X-Content-SHA256, X-Content-Length")
	w.WriteHeaders(h)
	totalLength := 0
	responseBody := make([]byte, 0)
	for {
		n, err := resp.Body.Read(b)
		if n > 0 {
			err := w.WriteChunkedBody(b[:n])
			if err != nil {
				log.Printf("Error writing chunked body: %v", err)
				return
			}
		}
		totalLength += n
		responseBody = append(responseBody, b[:n]...)
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Error reading response body: %v", err)
			return
		}

	}
	resBodyHashStr := fmt.Sprintf("%x", sha256.Sum256(responseBody))
	lenStr := strconv.Itoa(totalLength)
	err = w.WriteChunkedBodyDone(headers.Header{
		"X-Content-SHA256": resBodyHashStr,
		"X-Content-Length": lenStr,
	})
	if err != nil {
		log.Printf("Error finishing chunked body: %v", err)
		return
	}
}
func videoHandler(w *response.Writer, req *request.Request) {
	file, err := os.ReadFile("/Users/eutychuskoech/assets/vim.mp4")
	if err != nil {
		w.WriteStatusLine(500)
		w.WriteHeaders(headers.Header{"Content-Type": "text/html"})
		w.WriteBody([]byte("<html><head><title>500 Internal Server Error</title></head><body><h1>Internal Server Error</h1><p>Failed to read video file.</p></body></html>\n"))
		return
	}
	w.WriteStatusLine(200)
	h := response.GetDefaultHeaders(len(file))
	h.Set("Content-Type", "video/mp4")
	w.WriteHeaders(h)
	w.WriteBody(file)
}
func main() {
	server, err := server.Serve(port, handler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
