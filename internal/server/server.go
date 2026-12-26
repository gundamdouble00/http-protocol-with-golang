package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/gundamdouble00/http-from-tcp/internal/request"
	"github.com/gundamdouble00/http-from-tcp/internal/response"
)

type Server struct {
	listener net.Listener
	state    atomic.Bool
	handler  Handler
}

type Handler func(w *response.Writer, req *request.Request)

type HandlerError struct {
	StatusCode int
	Message    string
}

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := &Server{
		listener: listener,
		handler:  handler,
	}
	go server.listen()
	return server, nil
}

func (s *Server) Close() error {
	s.state.Store(true)
	return s.listener.Close()
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.state.Load() {
				return
			}

			log.Printf("Error accepting connection: %v", err)
			continue
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	req, err := request.RequestFromReader(conn)
	if err != nil {
		log.Print(err)
		return
	}

	writer := response.NewWriter()
	writer.IOWriter = conn
	s.handler(writer, req)
}
