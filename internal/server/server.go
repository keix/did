// Package server is the transport in front of the modules: HTTP now, with
// WebSocket to follow for messaging.
//
// Nothing here holds domain logic. Its job is to turn a request into a call
// on a module and a core error into a status code, so that a different
// transport can be put in front of the same modules without any of them
// noticing.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/keix/did/internal/core"
	"github.com/keix/did/internal/media"
)

// MediaPrefix is where a self-serving media driver is mounted.
const MediaPrefix = "/media/"

// Config is everything the server needs to come up.
type Config struct {
	Addr string
	Log  *slog.Logger

	// Media is the object store. Optional: without one, photographs cannot be
	// read or written and the rest of did carries on.
	Media media.Store
}

// Server is a did instance.
type Server struct {
	cfg  Config
	log  *slog.Logger
	http *http.Server
}

// New wires a server. It does not listen; Run does that.
func New(cfg Config) *Server {
	log := cfg.Log
	if log == nil {
		log = slog.Default()
	}

	s := &Server{cfg: cfg, log: log}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)

	// TODO(server): module routes mount here as each module gets a service
	// layer; handlers stay one call deep -- docs/TODO.md

	// A driver that can serve its own objects says so by having a Handler;
	// the local one does, an S3 one will not, and the server stays ignorant
	// of which it is holding.
	if h, ok := cfg.Media.(interface{ Handler() http.Handler }); ok {
		mux.Handle(MediaPrefix, http.StripPrefix(MediaPrefix, h.Handler()))
		log.Info("media served in process", "prefix", MediaPrefix)
	}

	s.http = &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	return s
}

// Run serves until the context is cancelled, then drains in flight requests.
func (s *Server) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.cfg.Addr)
	if err != nil {
		return err
	}
	s.log.Info("listening", "addr", ln.Addr().String())

	errc := make(chan error, 1)
	go func() {
		err := s.http.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errc <- err
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		s.log.Info("shutting down")
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()
		return s.http.Shutdown(shutdown)
	}
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

// Status maps a domain error onto HTTP. It is the only place in did that
// knows both vocabularies.
func Status(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, core.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, core.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, core.ErrInvalid):
		return http.StatusUnprocessableEntity
	case errors.Is(err, core.ErrForbidden):
		return http.StatusForbidden
	default:
		return http.StatusInternalServerError
	}
}
