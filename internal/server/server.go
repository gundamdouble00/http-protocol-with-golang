package server

import (
	"bytes"
	"fmt"
	"io"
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

type Handler func(w io.Writer, req *request.Request) *HandlerError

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

func WriteError(w io.Writer, handlerError HandlerError) error {
	var err error
	h := response.GetDefaultHeaders(len(handlerError.Message))
	if err = response.WriteStatusLine(w, response.StatusCode(handlerError.StatusCode)); err != nil {
		return err
	}

	if err = response.WriteHeaders(w, h); err != nil {
		return err
	}

	if _, err = w.Write([]byte(handlerError.Message)); err != nil {
		return err
	}

	return nil
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	req, err := request.RequestFromReader(conn)
	if err != nil {
		log.Print(err)
		return
	}

	buf := bytes.NewBuffer([]byte{})
	handlerErr := s.handler(buf, req)
	if handlerErr != nil {
		if err = WriteError(conn, *handlerErr); err != nil {
			log.Print(err)
		}
		return
	}

	if err = response.WriteStatusLine(conn, response.OK); err != nil {
		log.Print(err)
		return
	}

	h := response.GetDefaultHeaders(buf.Len())
	if err = response.WriteHeaders(conn, h); err != nil {
		log.Print(err)
		return
	}

	if _, err = buf.WriteTo(conn); err != nil {
		log.Print(err)
	}
}
