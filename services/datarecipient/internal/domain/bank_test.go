package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// Verifies: DR-0719
func TestOnlyAnActiveBankingBrandIsOffered(t *testing.T) {
	tests := []struct {
		name string
		bank domain.Bank
		want bool
	}{
		{name: "active banking", bank: domain.Bank{Status: "ACTIVE", Industries: []string{"banking"}}, want: true},
		{
			name: "active with more industries",
			bank: domain.Bank{Status: "ACTIVE", Industries: []string{"energy", "banking"}}, want: true,
		},
		{name: "inactive", bank: domain.Bank{Status: "INACTIVE", Industries: []string{"banking"}}, want: false},
		{name: "removed", bank: domain.Bank{Status: "REMOVED", Industries: []string{"banking"}}, want: false},
		{name: "energy only", bank: domain.Bank{Status: "ACTIVE", Industries: []string{"energy"}}, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.bank.Offered())
		})
	}
}
