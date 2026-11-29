package root

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
)

// Verifies: DR-0702, DR-0709, DR-0710
func TestAParticipantKeepsItsSigningKeyAfterARestartAndHasTheRedirectURIOfTheWebApp(t *testing.T) {
	setServe(t)

	cfg, err := loadConfig()
	require.NoError(t, err)

	pool := databasetest.New(t)
	require.NoError(t, migrate(t.Context(), pool))

	cases, err := newUseCases(pool, cfg)
	require.NoError(t, err)

	jwks := func() authserver.JWKS {
		p, err := newParticipant(t.Context(), pool, cfg, cases.mailer)
		require.NoError(t, err)

		ports := p.ports(cfg)
		assert.Equal(t, "https://localhost:8585/connect/callback", ports.RedirectURI)
		require.Error(t, ports.Ready(t.Context()), "no copy of the Register before a refresh")

		set, ok := ports.JWKS().(authserver.JWKS)
		require.True(t, ok)

		return set
	}

	first := jwks()
	require.Len(t, first.Keys, 1)
	assert.Equal(t, first, jwks(), "the second start")
}
