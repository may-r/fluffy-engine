package server

import (
	"context"
	"log/slog"
	"time"

	"github.com/miekg/dns"
	"github.com/user/fluffy-engine/internal/config"
)

type Server struct {
	cfg     *config.Config
	handler *Handler
	udpSrv  *dns.Server
	tcpSrv  *dns.Server
	logger  *slog.Logger
}

func NewServer(cfg *config.Config, handler *Handler, logger *slog.Logger) *Server {
	mux := dns.NewServeMux()
	mux.HandleFunc(".", handler.ServeDNS)

	udpSrv := &dns.Server{
		Addr:         cfg.Listen,
		Net:          "udp",
		Handler:      mux,
		UDPSize:      4096,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}

	tcpSrv := &dns.Server{
		Addr:         cfg.Listen,
		Net:          "tcp",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	return &Server{
		cfg:     cfg,
		handler: handler,
		udpSrv:  udpSrv,
		tcpSrv:  tcpSrv,
		logger:  logger,
	}
}

// ListenAndServe starts UDP and TCP listeners. Returns when ctx is cancelled.
func (s *Server) ListenAndServe(ctx context.Context) error {
	errCh := make(chan error, 2)

	go func() {
		s.logger.Info("DNS server listening", "addr", s.cfg.Listen, "proto", "udp")
		if err := s.udpSrv.ListenAndServe(); err != nil {
			errCh <- err
		}
	}()

	go func() {
		s.logger.Info("DNS server listening", "addr", s.cfg.Listen, "proto", "tcp")
		if err := s.tcpSrv.ListenAndServe(); err != nil {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.Shutdown(shutCtx)
	case err := <-errCh:
		return err
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	_ = s.udpSrv.ShutdownContext(ctx)
	_ = s.tcpSrv.ShutdownContext(ctx)
	return nil
}
