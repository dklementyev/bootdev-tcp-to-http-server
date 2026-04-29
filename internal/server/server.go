package server

import (
	"fmt"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"net"
	"sync/atomic"
)

type Server struct {
	Listener net.Listener
	IsClosed atomic.Bool
	Handler  Handler
	Writer   response.Writer
}

type Handler func(w *response.Writer, req *request.Request)

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("error during serving.")
	}

	server := &Server{
		Listener: listener,
		Handler:  handler,
	}

	go server.listen()
	return server, nil
}

func (s *Server) Close() error {
	s.IsClosed.Store(true)
	err := s.Listener.Close()

	return err
}

func (s *Server) listen() {
	for {
		connection, err := s.Listener.Accept()

		if err != nil {
			if s.IsClosed.Load() {
				return
			}
			fmt.Printf("Error during accepting new connection: %v", err)
			continue
		}

		go s.handle(connection)
	}
}

func (s *Server) handle(connection net.Conn) {
	defer connection.Close()
	writer := response.Writer{
		Writer: connection,
		State:  response.Initialized,
	}

	req, err := request.RequestFromReader(connection)
	if err != nil {
		fmt.Println("Error during requesting from reader.")
		return
	}

	s.Handler(&writer, req)
}
