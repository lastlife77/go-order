package server

import (
	"context"
	"net/http"
	"time"
)

type Server struct {
	httpServer *http.Server
	ShutdownCh chan struct{}
}

func NewServer() *Server {
	return &Server{
		ShutdownCh: make(chan struct{}),
	}
}

func (s *Server) Run(port string, handler http.Handler) error {
	s.httpServer = &http.Server{
		Addr:           ":" + port,
		Handler:        handler,
		MaxHeaderBytes: 1 << 20,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
	}

	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	close(s.ShutdownCh)
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) WaitForShutdown() {
	<-s.ShutdownCh
}
