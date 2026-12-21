package relayx

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"

	"github.com/ipfs/go-log/v2"
)

var (
	logger = log.Logger("relayx")
)

type Server struct {
	*serverOptions
	mu     sync.Mutex
	server *http.Server
}

func NewServer(o ...ServerOption) (*Server, error) {
	opts, err := newServerOptions(o...)
	if err != nil {
		return nil, err
	}
	return &Server{serverOptions: opts}, nil
}

func (rx *Server) Start() error {
	rx.mu.Lock()
	defer rx.mu.Unlock()
	if rx.server != nil {
		return nil
	}
	listen, err := net.Listen("tcp", rx.listenAddr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler: rx.ServeMux(),
	}
	rx.server = srv
	go func() {
		if err := srv.Serve(listen); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Errorw("server stopped erroneously", "error", err)
		}
	}()
	return nil
}

// Stop immediately closes the HTTP server without waiting for in-flight
// requests. Prefer StopContext when callers can wait for a graceful shutdown.
// Stop does not close the delegate indexer.
func (rx *Server) Stop() error {
	rx.mu.Lock()
	srv := rx.server
	rx.server = nil
	rx.mu.Unlock()
	if srv == nil {
		return nil
	}
	return srv.Close()
}

// StopContext stops accepting new connections and waits for in-flight requests
// to finish. If ctx expires, remaining connections are closed immediately.
// StopContext does not close the delegate indexer; the caller must Flush and
// Close it after StopContext returns so in-flight requests are not served
// against a closed DB.
func (rx *Server) StopContext(ctx context.Context) error {
	rx.mu.Lock()
	srv := rx.server
	rx.server = nil
	rx.mu.Unlock()
	if srv == nil {
		return nil
	}
	return srv.Shutdown(ctx)
}
