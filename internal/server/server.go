package server

import (
	"fmt"
	"io"
	"net"
	"strconv"
	"sync/atomic"

	"github.com/Eutychus-Kimutai/httpfromtcp/internal/request"
	"github.com/Eutychus-Kimutai/httpfromtcp/internal/response"
)

type Server struct {
	listener net.Listener
	closed   atomic.Bool
	Handler  Handler
}

type Handler func(w *response.Writer, req *request.Request)

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

func (s *Server) Close() error {
	s.closed.Store(true)
	err := s.listener.Close()
	if err != nil {
		return fmt.Errorf("Error closing server: %s", err)
	}
	return nil
}

func (s *Server) listen() error {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			status := s.closed.Load()
			if status {
				return nil
			}
			return fmt.Errorf("Error accepting connection: %s", err)
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	req, err := request.RequestFromReader(conn)
	if err != nil {
		fmt.Printf("Error parsing request: %s", err)
	}
	rw := response.NewWriter(conn)
	s.Handler(rw, req)
}

func WriteError(w io.Writer, h HandlerError) {
	status := strconv.Itoa(int(h.StatusCode))
	_, err := w.Write([]byte(status + ":" + h.Message))
	if err != nil {
		fmt.Print("Error writing error code")
	}
}

func Serve(port int, h Handler) (*Server, error) {
	portString := ":" + strconv.Itoa(port)
	l, err := net.Listen("tcp", portString)
	if err != nil {
		return nil, fmt.Errorf("Error at server: %s", err)
	}
	server := &Server{
		listener: l,
		Handler:  h,
	}
	go func() {
		err := server.listen()
		if err != nil {
			fmt.Print(err)
		}
	}()
	return server, nil
}
