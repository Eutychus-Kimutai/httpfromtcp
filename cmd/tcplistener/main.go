package main

import (
	"fmt"
	"log"
	"net"

	"github.com/Eutychus-Kimutai/httpfromtcp/internal/request"
)

func main() {
	listen, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Printf("Error listening: %s", err)
	}
	defer listen.Close()

	for {
		conn, err := listen.Accept()
		if err != nil {
			log.Printf("Error establishing connection: %s", err)
			return
		}
		log.Print("Connection accepted")
		go func(c net.Conn) {
			r, err := request.RequestFromReader(c)
			if err != nil {
				log.Printf("error reading reqiest: %s", err)
			}
			fmt.Printf("Request line:\n- Method: %s\n- Target: %s\n- Version: %s\n", r.RequestLine.Method, r.RequestLine.RequestTarget, r.RequestLine.HttpVersion)
			fmt.Printf("Headers:\n - content-type: %s\n- host: %s\n - user-agent: %s\n - accept: %s\n - content-length: %s\n", r.Headers["content-type"], r.Headers["host"], r.Headers["user-agent"], r.Headers["accept"], r.Headers["content-length"])
			fmt.Printf("Body:\n%s", r.Body)
		}(conn)
	}
}
