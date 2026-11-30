package httpserver_test

import (
	"net"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/httpserver"
)

func TestListenAndServeStopsWithAnErrorWhenAListenerFails(t *testing.T) {
	inUse, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = inUse.Close() })

	err = httpserver.ListenAndServe(t.Context(), []httpserver.Listener{
		{Port: 0, Handler: http.NotFoundHandler()},
		{Port: inUse.Addr().(*net.TCPAddr).Port, Handler: http.NotFoundHandler()},
	})

	assert.ErrorContains(t, err, "address already in use")
}
