package app_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/dataholder/internal/app"
	"github.com/lukemundy/cdr-lab/services/dataholder/internal/domain"
)

// labRegistration returns the registration that a software product of the lab seed makes at a bank.
func labRegistration(t *testing.T, softwareProductID string) domain.Registration {
	t.Helper()

	data, err := os.ReadFile("../../../register/seed/example.json")
	require.NoError(t, err)

	var seed struct {
		DataRecipients []struct {
			DataRecipientBrands []struct {
				SoftwareProducts []struct {
					SoftwareProductID   string   `json:"softwareProductId"`
					RedirectURIs        []string `json:"redirectUris"`
					SectorIdentifierURI string   `json:"sectorIdentifierUri"`
				} `json:"softwareProducts"`
			} `json:"dataRecipientBrands"`
		} `json:"dataRecipients"`
	}
	require.NoError(t, json.Unmarshal(data, &seed))

	for _, r := range seed.DataRecipients {
		for _, b := range r.DataRecipientBrands {
			for _, p := range b.SoftwareProducts {
				if p.SoftwareProductID == softwareProductID {
					return domain.Registration{
						SoftwareID: p.SoftwareProductID, RedirectURIs: p.RedirectURIs,
						SectorIdentifierURI: p.SectorIdentifierURI,
					}
				}
			}
		}
	}

	t.Fatalf("the lab seed has no software product %s", softwareProductID)

	return domain.Registration{}
}

// The redirect URIs of sorrel and basalt are both on localhost, so only their sector identifier URIs give them
// different sector identifiers (services/datarecipient/design/participation.md, DR-0756).
//
// Verifies: DR-0730, DH-0509, DH-0510
func TestOneCustomerHasADifferentSubjectForEachPresetDataRecipientBrandOfTheLab(t *testing.T) {
	consents, _ := newConsents(t)
	sorrel := labRegistration(t, "721450c3-5659-4316-aa02-934606b0f20c")
	basalt := labRegistration(t, "0102a42c-3dca-4db4-af30-3c4b3fe87413")

	assert.Equal(t, "sorrel", app.SectorIdentifier(sorrel))
	assert.Equal(t, "basalt", app.SectorIdentifier(basalt))

	var subjects []string

	for _, r := range []domain.Registration{sorrel, basalt} {
		request := consentRequest()
		request.SoftwareID = r.SoftwareID
		request.SectorIdentifier = app.SectorIdentifier(r)

		confirmation, err := consents.Confirm(t.Context(), request, []string{"account-1"})
		require.NoError(t, err)

		subjects = append(subjects, confirmation.Subject)
	}

	assert.NotEqual(t, subjects[0], subjects[1])
}
