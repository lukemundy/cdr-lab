// Package registerclient fetches the banks and the data recipients from the Register through the CDR client library.
package registerclient

import (
	"context"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var _ app.Register = Client{}

type Client struct {
	CDR *cdrclient.Client
}

func (c Client) Banks(ctx context.Context) ([]domain.Bank, error) {
	brands, err := c.CDR.DataHolderBrands(ctx)
	if err != nil {
		return nil, err
	}

	banks := make([]domain.Bank, 0, len(brands))
	for _, b := range brands {
		banks = append(banks, domain.Bank{
			BrandID: b.DataHolderBrandID, Name: b.BrandName, Issuer: b.EndpointDetail.InfosecBaseURI,
			ResourceBaseURI: b.EndpointDetail.ResourceBaseURI,
			LogoURI:         b.LogoURI, Status: b.Status, Industries: b.Industries, JWKSEndpoint: signedJWTKeys(b),
		})
	}

	return banks, nil
}

func (c Client) RecipientBaseURI(ctx context.Context) (string, error) {
	return c.CDR.RecipientBaseURI(ctx)
}

const signedJWT = "SIGNED-JWT"

func signedJWTKeys(b cdrclient.DataHolderBrand) string {
	for _, d := range b.AuthDetails {
		if d.RegisterUType == signedJWT {
			return d.JWKSEndpoint
		}
	}

	return ""
}

func (c Client) DataRecipients(ctx context.Context) ([]app.DataRecipient, error) {
	entities, err := c.CDR.DataRecipients(ctx)
	if err != nil {
		return nil, err
	}

	recipients := make([]app.DataRecipient, 0, len(entities))
	for _, e := range entities {
		r := app.DataRecipient{AccreditationNumber: e.AccreditationNumber}
		for _, b := range e.DataRecipientBrands {
			r.BrandIDs = append(r.BrandIDs, b.DataRecipientBrandID)
		}

		recipients = append(recipients, r)
	}

	return recipients, nil
}
