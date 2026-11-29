package domain

import "slices"

// Bank is a data holder brand of the Register.
type Bank struct {
	BrandID string
	Name    string
	// Issuer is the infosecBaseUri of the brand.
	Issuer          string
	ResourceBaseURI string
	LogoURI         string
	Status          string
	Industries      []string
}

const (
	brandStatusActive = "ACTIVE"
	industryBanking   = "banking"
)

// Offered is true for a bank that a member can connect.
func (b Bank) Offered() bool {
	return b.Status == brandStatusActive && slices.Contains(b.Industries, industryBanking)
}
