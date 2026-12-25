package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/gundamdouble00/http-from-tcp/internal/response"
)

type Server struct {
	listener net.Listener
	state    atomic.Bool
}

func Serve(port int) (*Server, error) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := &Server{listener: l}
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

			log.Print(err)
			continue
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	err := response.WriteStatusLine(conn, response.OK)
	if err != nil {
		log.Print(err)
		return
	}

	err = response.WriteHeaders(conn, response.GetDefaultHeaders(0))
	if err != nil {
		log.Print(err)
	}
}
