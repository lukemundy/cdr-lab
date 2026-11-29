package app_test

import (
	"flag"
	"testing"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventsourcingtest"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var update = flag.Bool("update", false, "write the event golden file in testdata")

// The samples show that an event has only IDs, times, codes, counts and the choices of the consent, and no personal
// information other than the member ID.
//
// Verifies: RLS-0080, RLS-0081, RLS-0082, RLS-0083, RLS-0084, RLS-0085, RLS-0086, RLS-0087, RLS-0088, DR-0829
func TestTheEncodedSampleOfEachEventTypeIsTheEventGoldenFile(t *testing.T) {
	golden := eventsourcingtest.NewGolden("testdata/events.golden.json")
	eventsourcingtest.Add(golden, app.ConsentType, []domain.ConsentEvent{
		domain.ConsentGiven{
			ConsentID: "0f7d3c1e-5b2a-4c8d-9e6f-1a2b3c4d5e6f", MemberID: 42,
			BankBrandID: "d7385786-d8b1-4d4b-bb80-b21616df1a4d",
			Scopes:      []string{"bank:accounts.basic:read", "bank:transactions:read"},
			SharingDays: 90, ConsentVersion: 1, ReplacesConsentID: "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d",
		},
		domain.AuthorisationGranted{
			CDRArrangementID: "5e4b0f0e-8f2a-4c11-9d55-2a7c0e1f9b31",
			ExpiresAt:        time.Date(2027, 2, 27, 8, 0, 0, 0, time.UTC),
		},
		domain.AuthorisationNotGranted{
			ErrorCode: "flow_expired", EndedAt: time.Date(2026, 11, 29, 8, 30, 0, 0, time.UTC),
		},
		domain.ConsentExpired{ExpiredAt: time.Date(2027, 2, 27, 8, 0, 0, 0, time.UTC)},
		domain.ConsentWithdrawn{
			Method: domain.WithdrawnByReplacement, ReplacedBy: "2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e",
			WithdrawnAt: time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC),
		},
		domain.CollectionEndedByBank{
			DataHolderBrandID: "d7385786-d8b1-4d4b-bb80-b21616df1a4d",
			ReceivedAt:        time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC),
		},
		domain.ConsentDataDeleted{},
		domain.CollectionSucceeded{
			StartedAt: time.Date(2026, 11, 29, 8, 1, 0, 0, time.UTC),
			EndedAt:   time.Date(2026, 11, 29, 8, 1, 3, 0, time.UTC), Trigger: domain.TriggerFirst, Accounts: 3,
			Transactions: 120,
		},
		domain.CollectionFailed{
			StartedAt: time.Date(2026, 11, 30, 2, 17, 0, 0, time.UTC),
			EndedAt:   time.Date(2026, 11, 30, 2, 17, 1, 0, time.UTC), Trigger: domain.TriggerScheduled,
			Reason: domain.ArrangementEnded,
		},
		domain.NotificationSent{Kind: domain.ReceiptOfConsent, SentAt: time.Date(2026, 11, 29, 8, 0, 5, 0, time.UTC)},
	}...)
	golden.Check(t, *update)
}
