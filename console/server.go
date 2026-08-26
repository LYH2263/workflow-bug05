package console

import (
	"context"
	"net/http"
	"time"

	"github.com/LYH2263/go-workflow"
)

// Server serves workflow management HTTP API.
type Server struct {
	eng  *workflow.Engine
	addr string
	srv  *http.Server
}

// NewServer creates a console server.
func NewServer(eng *workflow.Engine, addr string) *Server {
	s := &Server{eng: eng, addr: addr}
	mux := http.NewServeMux()
	s.register(mux)
	s.srv = &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return s
}

// Start blocks until ctx is canceled.
func (s *Server) Start(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()
	select {
	case <-ctx.Done():
		shCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = s.srv.Shutdown(shCtx)
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}
