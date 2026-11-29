package domain_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const bankBrandID = "d7385786-d8b1-4d4b-bb80-b21616df1a4d"

func consentForm() domain.ConsentForm {
	return domain.ConsentForm{
		BankBrandID:       bankBrandID,
		SharingPeriodDays: 90,
		ConsentVersion:    domain.ConsentTextVersion,
	}
}

// Verifies: DR-0807, DR-0808, DR-0809
func TestTheAccountClusterIsRequiredAndTheTransactionClusterIsOptional(t *testing.T) {
	choices, err := domain.NewConsentChoices(consentForm())
	require.NoError(t, err)
	assert.Equal(t, []string{"bank:accounts.basic:read"}, choices.Scopes)
	assert.False(t, choices.SharesTransactions())

	form := consentForm()
	form.Transactions = true
	choices, err = domain.NewConsentChoices(form)
	require.NoError(t, err)
	assert.Equal(t, []string{"bank:accounts.basic:read", "bank:transactions:read"}, choices.Scopes)
	assert.True(t, choices.SharesTransactions())
}

// Verifies: DR-0902
func TestTheRequestScopesAreOpenIDAndTheScopesOfTheClusters(t *testing.T) {
	choices, err := domain.NewConsentChoices(consentForm())
	require.NoError(t, err)

	assert.Equal(t, []string{"openid", "bank:accounts.basic:read"}, choices.RequestScopes())
}

// Verifies: DR-0818, DR-0820
func TestEachSharingPeriodIsADurationInDays(t *testing.T) {
	for _, days := range []int{30, 90, 180, 365} {
		form := consentForm()
		form.SharingPeriodDays = days

		choices, err := domain.NewConsentChoices(form)

		require.NoError(t, err, days)
		assert.Equal(t, time.Duration(days)*24*time.Hour, choices.SharingDuration())
	}

	form := consentForm()
	form.SharingPeriodDays = 365
	choices, err := domain.NewConsentChoices(form)
	require.NoError(t, err)
	assert.InDelta(t, 31_536_000, choices.SharingDuration().Seconds(), 0)
}

// Verifies: DR-0822, DR-0832
func TestAConsentWithNoSharingPeriodOrAnUnknownTextVersionHasAFieldError(t *testing.T) {
	tests := []struct {
		name  string
		form  domain.ConsentForm
		field string
	}{
		{
			name:  "no sharing period",
			form:  domain.ConsentForm{BankBrandID: bankBrandID, ConsentVersion: domain.ConsentTextVersion},
			field: "sharingPeriodDays",
		},
		{name: "a period that the page does not offer", form: domain.ConsentForm{
			BankBrandID: bankBrandID, SharingPeriodDays: 400, ConsentVersion: domain.ConsentTextVersion,
		}, field: "sharingPeriodDays"},
		{name: "an earlier text version", form: domain.ConsentForm{
			BankBrandID: bankBrandID, SharingPeriodDays: 90, ConsentVersion: domain.ConsentTextVersion - 1,
		}, field: "consentVersion"},
		{name: "an unknown text version", form: domain.ConsentForm{
			BankBrandID: bankBrandID, SharingPeriodDays: 90, ConsentVersion: domain.ConsentTextVersion + 1,
		}, field: "consentVersion"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := domain.NewConsentChoices(tc.form)

			var validation domain.ValidationError
			require.ErrorAs(t, err, &validation)
			require.Len(t, validation.Errors, 1)
			assert.Equal(t, tc.field, validation.Errors[0].Field)
		})
	}
}

// Verifies: DR-0832
func TestTheConsentTextVersionIsTheNewestTextOfTheWebApp(t *testing.T) {
	// The web app sends the version of the newest text, and the domain accepts only that version.
	files, err := filepath.Glob("../../../../web/apps/datarecipient-app/src/consent/v*.tsx")
	require.NoError(t, err)

	versionFile := regexp.MustCompile(`/v([0-9]+)\.tsx$`)
	newest := 0

	for _, file := range files {
		match := versionFile.FindStringSubmatch(file)
		require.NotNil(t, match, file)

		version, err := strconv.Atoi(match[1])
		require.NoError(t, err)

		newest = max(newest, version)
	}

	assert.Equal(t, domain.ConsentTextVersion, newest)

	text, err := os.ReadFile(filepath.Join(filepath.Dir(files[0]), "v"+strconv.Itoa(newest)+".tsx"))
	require.NoError(t, err)
	assert.Contains(t, string(text), "export const version = "+strconv.Itoa(newest)+";")
}

func given(t *testing.T) domain.ConsentState {
	t.Helper()

	choices, err := domain.NewConsentChoices(consentForm())
	require.NoError(t, err)

	events, err := domain.HandleConsent(domain.ConsentState{}, domain.GiveConsent{
		ConsentID: "c-1", MemberID: 42, Choices: choices,
	})
	require.NoError(t, err)

	return apply(domain.ConsentState{}, events)
}

func apply(state domain.ConsentState, events []domain.ConsentEvent) domain.ConsentState {
	for _, e := range events {
		state = domain.ApplyConsent(state, e)
	}

	return state
}

// Verifies: DR-0831
func TestAConsentRecordsTheAuthorisationOfTheBank(t *testing.T) {
	expires := time.Date(2027, 2, 27, 8, 0, 0, 0, time.UTC)

	events, err := domain.HandleConsent(given(t), domain.GrantAuthorisation{
		CDRArrangementID: "arr-1", ExpiresAt: expires,
	})

	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{domain.AuthorisationGranted{CDRArrangementID: "arr-1", ExpiresAt: expires}},
		events)

	state := apply(given(t), events)
	assert.Equal(t, domain.ConsentAuthorised, state.Outcome)
	assert.Equal(t, int64(42), state.MemberID)
}

// Verifies: DR-0831, DR-0840
func TestAFlowWithNoAuthorisationRecordsTheErrorCode(t *testing.T) {
	for code, want := range map[string]string{
		"access_denied":       "access_denied",
		"registration_failed": "registration_failed",
		"server error!":       "unknown_error",
		"":                    "unknown_error",
	} {
		events, err := domain.HandleConsent(given(t), domain.RefuseAuthorisation{ErrorCode: code})

		require.NoError(t, err)
		assert.Equal(t, []domain.ConsentEvent{domain.AuthorisationNotGranted{ErrorCode: want}}, events, code)
	}
}

// Verifies: DR-0909
func TestAFlowHasOneOutcomeOnly(t *testing.T) {
	state := apply(given(t), []domain.ConsentEvent{domain.AuthorisationNotGranted{ErrorCode: "access_denied"}})

	_, err := domain.HandleConsent(state, domain.GrantAuthorisation{CDRArrangementID: "arr-1"})
	require.ErrorIs(t, err, domain.ErrFlowEnded)

	_, err = domain.HandleConsent(state, domain.RefuseAuthorisation{ErrorCode: "access_denied"})
	require.ErrorIs(t, err, domain.ErrFlowEnded)
}

func TestAConsentIsGivenOneTimeAndAnOutcomeNeedsAConsent(t *testing.T) {
	_, err := domain.HandleConsent(given(t), domain.GiveConsent{ConsentID: "c-1"})
	require.ErrorIs(t, err, domain.ErrConsentExists)

	_, err = domain.HandleConsent(domain.ConsentState{}, domain.RefuseAuthorisation{ErrorCode: "access_denied"})
	require.ErrorIs(t, err, domain.ErrConsentNotFound)
}

func authorised(t *testing.T, expires time.Time) domain.ConsentState {
	t.Helper()

	return apply(given(t), []domain.ConsentEvent{
		domain.AuthorisationGranted{CDRArrangementID: "arr-1", ExpiresAt: expires},
	})
}

// Verifies: DR-0834, DR-0830
func TestAConsentExpiresAtTheEndOfItsSharingPeriodWithThatTime(t *testing.T) {
	expires := time.Date(2027, 2, 27, 8, 0, 0, 0, time.UTC)

	_, err := domain.HandleConsent(authorised(t, expires), domain.ExpireConsent{At: expires.Add(-time.Second)})
	require.ErrorIs(t, err, domain.ErrConsentNotEnded, "before the end")

	events, err := domain.HandleConsent(authorised(t, expires), domain.ExpireConsent{At: expires.Add(time.Minute)})
	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{domain.ConsentExpired{ExpiredAt: expires}}, events)

	expired := apply(authorised(t, expires), events)
	_, err = domain.HandleConsent(expired, domain.ExpireConsent{At: expires.Add(time.Hour)})
	require.ErrorIs(t, err, domain.ErrConsentNotEnded, "a second end")

	_, err = domain.HandleConsent(given(t), domain.ExpireConsent{At: expires})
	require.ErrorIs(t, err, domain.ErrConsentNotEnded, "a consent with no authorisation")
}

// Verifies: DR-0835, DR-0831
func TestTheDeletionOfTheDataIsRecordedOneTimeAfterTheEnd(t *testing.T) {
	expires := time.Date(2027, 2, 27, 8, 0, 0, 0, time.UTC)

	_, err := domain.HandleConsent(authorised(t, expires), domain.RecordDataDeletion{})
	require.ErrorIs(t, err, domain.ErrConsentNotEnded)

	expired := apply(authorised(t, expires), []domain.ConsentEvent{domain.ConsentExpired{ExpiredAt: expires}})
	events, err := domain.HandleConsent(expired, domain.RecordDataDeletion{})
	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{domain.ConsentDataDeleted{}}, events)

	_, err = domain.HandleConsent(apply(expired, events), domain.RecordDataDeletion{})
	require.ErrorIs(t, err, domain.ErrConsentNotEnded)
}

// Verifies: DR-0837, DR-0830
func TestAFlowThatExpiredRecordsTheTimeOfItsEnd(t *testing.T) {
	ended := time.Date(2026, 11, 29, 8, 30, 0, 0, time.UTC)

	events, err := domain.HandleConsent(given(t), domain.RefuseAuthorisation{ErrorCode: "flow_expired", EndedAt: ended})

	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{domain.AuthorisationNotGranted{ErrorCode: "flow_expired", EndedAt: ended}},
		events)
}
