package httpserver

import (
	"context"
	"net/http"
	"time"
)

type Server struct {
	httpServer *http.Server
}

func NewHttpServer(host, port string, handler http.Handler) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:           host + ":" + port,
			Handler:        handler,
			MaxHeaderBytes: 1 << 20, // 1 MB
			ReadTimeout:    10 * time.Second,
		},
	}
}

// Start - Запуск сервера
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown - Остановка сервера
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
