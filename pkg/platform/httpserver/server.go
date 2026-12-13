package httpserver

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"
)

// Shorter than 10 seconds, the default wait before a container stop sends SIGKILL.
const shutdownTimeout = 5 * time.Second

type Listener struct {
	Port    int
	Handler http.Handler
	// TLSConfig is nil for plain HTTP.
	TLSConfig *tls.Config
}

// ListenAndServe serves all listeners until ctx ends or one listener fails, and then stops all of them.
func ListenAndServe(ctx context.Context, listeners []Listener) error {
	return serve(ctx, listeners, bindPort)
}

type bindFunc func(ctx context.Context, l Listener) (net.Listener, error)

func bindPort(ctx context.Context, l Listener) (net.Listener, error) {
	return (&net.ListenConfig{}).Listen(ctx, "tcp", ":"+strconv.Itoa(l.Port))
}

func serve(ctx context.Context, listeners []Listener, bind bindFunc) error {
	bound, err := bindAll(ctx, listeners, bind)
	if err != nil {
		return err
	}

	servers := make([]*http.Server, 0, len(listeners))
	serveErr := make(chan error, len(listeners))

	for i, l := range listeners {
		srv := newServer(l)

		servers = append(servers, srv)

		// net/http changes srv.TLSConfig when the server starts, so read it only before the start.
		useTLS := l.TLSConfig != nil
		go func() {
			if useTLS {
				serveErr <- srv.ServeTLS(bound[i], "", "")
				return
			}

			serveErr <- srv.Serve(bound[i])
		}()

		slog.InfoContext(ctx, "server started", "server.port", l.Port, "tls", useTLS)
	}

	select {
	case err = <-serveErr:
	case <-ctx.Done():
	}

	slog.InfoContext(ctx, "servers stopping")

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	for _, srv := range servers {
		err = errors.Join(err, srv.Shutdown(shutdownCtx))
	}

	return err
}

func newServer(l Listener) *http.Server {
	return &http.Server{
		Handler:           l.Handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		TLSConfig:         l.TLSConfig,
	}
}

// bindAll binds all ports before any server starts, so that a port in use stops the start before any server runs.
func bindAll(ctx context.Context, listeners []Listener, bind bindFunc) ([]net.Listener, error) {
	bound := make([]net.Listener, 0, len(listeners))

	for _, l := range listeners {
		ln, err := bind(ctx, l)
		if err != nil {
			for _, b := range bound {
				_ = b.Close()
			}

			return nil, err
		}

		bound = append(bound, ln)
	}

	return bound, nil
}
