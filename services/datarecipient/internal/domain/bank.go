package domain

import "slices"

type Bank struct {
	BrandID string
	Name    string
	// Issuer is the brand's infosecBaseUri.
	Issuer          string
	ResourceBaseURI string
	LogoURI         string
	Status          string
	Industries      []string
	// JWKSEndpoint is the jwksEndpoint of the brand's SIGNED-JWT authDetails, which verifies its notices.
	JWKSEndpoint string
}

const (
	brandStatusActive = "ACTIVE"
	industryBanking   = "banking"
)

func (b Bank) Offered() bool {
	return b.Status == brandStatusActive && slices.Contains(b.Industries, industryBanking)
}
