package httpserver

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openListeners keeps each port bound until serve takes it, so that no other process can take the port.
func openListeners(t *testing.T, n int) ([]int, bindFunc) {
	t.Helper()

	byPort := make(map[int]net.Listener, n)
	ports := make([]int, 0, n)

	for range n {
		ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		t.Cleanup(func() { _ = ln.Close() })

		port := ln.Addr().(*net.TCPAddr).Port
		byPort[port] = ln
		ports = append(ports, port)
	}

	return ports, func(_ context.Context, l Listener) (net.Listener, error) { return byPort[l.Port], nil }
}

func get(t *testing.T, port int, path string) (int, error) {
	t.Helper()

	url := "http://127.0.0.1:" + strconv.Itoa(port) + path

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}

	defer func() { _ = resp.Body.Close() }()

	return resp.StatusCode, nil
}

func noContent(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }

func TestServeServesEachListenerUntilTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	ports, bind := openListeners(t, 2)
	stopped := make(chan error, 1)

	go func() {
		stopped <- serve(ctx, []Listener{
			{Port: ports[0], Handler: http.HandlerFunc(noContent)},
			{Port: ports[1], Handler: http.HandlerFunc(noContent)},
		}, bind)
	}()

	for _, port := range ports {
		code, err := get(t, port, "/")
		require.NoError(t, err)
		assert.Equal(t, http.StatusNoContent, code)
	}

	cancel()

	assert.NoError(t, <-stopped)
}

// Verifies: SRV-0014
func TestAnOpenRequestCompletesWhenTheServersStop(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	ports, bind := openListeners(t, 1)
	started := make(chan struct{})
	stopped := make(chan error, 1)

	go func() {
		stopped <- serve(ctx, []Listener{{
			Port: ports[0],
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/slow" {
					close(started)
					time.Sleep(200 * time.Millisecond)
				}

				w.WriteHeader(http.StatusNoContent)
			}),
		}}, bind)
	}()

	status := make(chan int, 1)

	go func() {
		code, _ := get(t, ports[0], "/slow")
		status <- code
	}()

	<-started
	cancel()

	assert.Equal(t, http.StatusNoContent, <-status)
	assert.NoError(t, <-stopped)
}

// Verifies: SRV-0004, SRV-0005, SRV-0006, SRV-0007
func TestEachServerLimitsTheTimeOfARequestAndOfAnIdleConnection(t *testing.T) {
	srv := newServer(Listener{Port: 8080})

	assert.Equal(t, 5*time.Second, srv.ReadHeaderTimeout)
	assert.Equal(t, 30*time.Second, srv.ReadTimeout)
	assert.Equal(t, 60*time.Second, srv.WriteTimeout)
	assert.Equal(t, 120*time.Second, srv.IdleTimeout)
}

// Verifies: SRV-0014
func TestTheServersWaitAtMost5SecondsForTheOpenRequestsAtAStop(t *testing.T) {
	assert.Equal(t, 5*time.Second, shutdownTimeout)
}
