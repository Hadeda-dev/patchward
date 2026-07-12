package proxy

import (
	"context"
	"fmt"
	"log/slog"
	"net"
)

// Server represents the Postgres proxy.
type Server struct {
	cfg    Config
	audit  AuditLogger
	listener net.Listener
}

// Config for the proxy server.
type Config struct {
	ProxyPort int
	PGHost    string
	PGPort    int
}

// AuditLogger interface for logging decisions.
type AuditLogger interface {
	Log(entry any) error
	Close() error
}

// New creates a new proxy server.
func New(cfg Config, audit AuditLogger) (*Server, error) {
	return &Server{
		cfg:   cfg,
		audit: audit,
	}, nil
}

// Start begins listening for incoming connections.
func (s *Server) Start(ctx context.Context) error {
	addr := fmt.Sprintf(":%d", s.cfg.ProxyPort)
	var err error
	s.listener, err = net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	defer s.listener.Close()

	slog.Info("proxy listening", "addr", addr)

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
				slog.Error("accept error", "error", err)
				continue
			}
		}
		go s.handleConnection(conn)
	}
}

// Stop gracefully stops the proxy server.
func (s *Server) Stop() {
	if s.listener != nil {
		s.listener.Close()
	}
}

func (s *Server) handleConnection(client net.Conn) {
	defer client.Close()
	slog.Info("new connection", "remote", client.RemoteAddr())

	// TODO: Connect to upstream Postgres and proxy the wire protocol
	// TODO: Apply policy engine decisions
	// TODO: Audit log every query
}
