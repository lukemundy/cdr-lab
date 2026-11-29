package app_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const newConsentID = "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d"

// revoker is the CDR client library for the revocation. It gives err for each revocation.
type revoker struct {
	err         error
	revocations []cdrclient.Revocation
}

func (r *revoker) RevokeArrangement(_ context.Context, revocation cdrclient.Revocation) error {
	r.revocations = append(r.revocations, revocation)

	return r.err
}

// attention makes the connection of consentID need attention.
func attention(t *testing.T, c *consentsTest) {
	t.Helper()

	require.NoError(t, app.ConsentType.Execute(t.Context(), c.events, consentID, domain.RecordCollectionFailure{
		StartedAt: startTime, EndedAt: startTime, Trigger: domain.TriggerScheduled, Reason: domain.ArrangementEnded,
	}))
}

// Verifies: DR-0919, DR-0921
func TestANewConsentReplacesOnlyAConnectionOfTheMemberAtTheBankThatNeedsAttention(t *testing.T) {
	replaces := form()
	replaces.ReplacesConsentID = consentID

	c := connected(t)
	_, err := c.consents.Give(t.Context(), member, customer, replaces)
	require.ErrorIs(t, err, app.ErrNotReplaceable, "a connection that does not need attention")

	attention(t, c)

	other := replaces
	other.BankBrandID = "redgum"
	c.consents.Banks = banksOf{consentBank, {BrandID: "redgum", Name: "Redgum Bank"}}
	_, err = c.consents.Give(t.Context(), member, customer, other)
	require.ErrorIs(t, err, app.ErrNotReplaceable, "a different bank")

	_, err = c.consents.Give(t.Context(), 7, customer, replaces)
	require.ErrorIs(t, err, app.ErrNotReplaceable, "a different member")

	unknown := replaces
	unknown.ReplacesConsentID = "9d8c7b6a-5f4e-4d3c-8b2a-1f0e9d8c7b6a"
	_, err = c.consents.Give(t.Context(), member, customer, unknown)
	require.ErrorIs(t, err, app.ErrNotReplaceable, "no consent")

	c.consents.NewID = func() string { return newConsentID }
	id, err := c.consents.Give(t.Context(), member, customer, replaces)
	require.NoError(t, err)

	state, _, err := app.ConsentType.Load(t.Context(), c.events, id)
	require.NoError(t, err)
	assert.Equal(t, consentID, state.Replaces)
}

func newReplacementEnds(c *consentsTest, ends *memoryEnds, cdr *revoker) app.ConsentEnds {
	e := newEnds(c, ends)
	e.Banks, e.Registrations, e.CDR = banksOf{consentBank}, fakeRegistration{}, cdr

	return e
}

func replacement(at time.Time) app.Replacement {
	return app.Replacement{ConsentID: consentID, ReplacedBy: newConsentID, ReplacedAt: at}
}

// Verifies: DR-0920, DR-0830, DR-0831, CDRC-0089
func TestAReplacedConnectionEndsAndItsArrangementIsRevokedBeforeItsDataIsDeleted(t *testing.T) {
	for name, revokeErr := range map[string]error{
		"204": nil,
		"422": fmt.Errorf("%w: 422", cdrclient.ErrArrangementNotValid),
	} {
		t.Run(name, func(t *testing.T) {
			c := connected(t)
			attention(t, c)

			replacedAt := startTime.Add(time.Hour)
			c.now = replacedAt.Add(5 * time.Minute)
			ends := &memoryEnds{replacements: []app.Replacement{replacement(replacedAt)}, deleteOK: true}
			cdr := &revoker{err: revokeErr}

			count, err := newReplacementEnds(c, ends, cdr).EndReplacements(t.Context())

			require.NoError(t, err)
			assert.Equal(t, 1, count)
			assert.Equal(t, []cdrclient.Revocation{{
				Issuer: bankIssuer, ClientID: bankClient, CDRArrangementID: "arrangement-1",
			}}, cdr.revocations)
			assert.Equal(t, []string{consentID}, ends.deleted)
			events := c.events.events(t)
			assert.Equal(t, []domain.ConsentEvent{
				domain.ConsentReplaced{ReplacedBy: newConsentID, ReplacedAt: replacedAt}, domain.ConsentDataDeleted{},
			}, events[len(events)-2:])
		})
	}
}

// Verifies: DR-0922
func TestAFailedRevocationKeepsTheDataAndIsTriedAgainFor1Hour(t *testing.T) {
	c := connected(t)
	attention(t, c)

	replacedAt := startTime.Add(time.Hour)
	ends := &memoryEnds{replacements: []app.Replacement{replacement(replacedAt)}, deleteOK: true}
	cdr := &revoker{err: &cdrclient.ResponseError{Status: http.StatusServiceUnavailable}}

	c.now = replacedAt.Add(5 * time.Minute)
	_, err := newReplacementEnds(c, ends, cdr).EndReplacements(t.Context())
	require.Error(t, err)
	assert.Empty(t, ends.deleted, "the data stays for the next attempt")

	c.now = replacedAt.Add(10 * time.Minute)
	_, err = newReplacementEnds(c, ends, cdr).EndReplacements(t.Context())
	require.Error(t, err)
	assert.Len(t, cdr.revocations, 2)
	assert.Empty(t, ends.deleted)

	c.now = replacedAt.Add(app.RevocationRetry)
	_, err = newReplacementEnds(c, ends, cdr).EndReplacements(t.Context())

	require.Error(t, err, "the deletion with no revocation is an error to see in the logs")
	assert.Equal(t, []string{consentID}, ends.deleted)

	var replaced, deleted int

	for _, e := range c.events.events(t) {
		switch e.(type) {
		case domain.ConsentReplaced:
			replaced++
		case domain.ConsentDataDeleted:
			deleted++
		}
	}

	assert.Equal(t, 1, replaced, "one record of the replacement")
	assert.Equal(t, 1, deleted)
}

func TestAReplacementThatCannotBeRecordedRevokesNothing(t *testing.T) {
	c := newConsentsTest()
	c.give(t)

	ends := &memoryEnds{replacements: []app.Replacement{replacement(startTime)}, deleteOK: true}
	cdr := &revoker{}

	_, err := newReplacementEnds(c, ends, cdr).EndReplacements(t.Context())

	require.ErrorIs(t, err, domain.ErrConsentNotEnded)
	assert.Empty(t, cdr.revocations)
	assert.Empty(t, ends.deleted)
}
