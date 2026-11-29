package cdrclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// ErrArrangementNotValid is a 422: the data holder has no current arrangement with the ID.
var ErrArrangementNotValid = errors.New("cdrclient: the arrangement is not valid at the data holder")

type Revocation struct {
	Issuer           string
	ClientID         string
	CDRArrangementID string
}

func (c *Client) RevokeArrangement(ctx context.Context, revocation Revocation) error {
	provider, err := c.provider(ctx, revocation.Issuer)
	if err != nil {
		return err
	}

	if provider.RevocationEndpoint == "" {
		return errors.New("cdrclient: the OpenID Provider configuration has no cdr_arrangement_revocation_endpoint")
	}

	form, err := c.clientAuthentication(revocation.ClientID, revocation.Issuer)
	if err != nil {
		return err
	}

	form.Set("cdr_arrangement_id", revocation.CDRArrangementID)

	_, err = c.do(ctx, call{
		method: http.MethodPost, target: provider.RevocationEndpoint, route: endpointRoute(provider.RevocationEndpoint),
		mutual: true, contentType: formContentType, body: []byte(form.Encode()), accept: http.StatusNoContent,
	})

	responseErr, ok := errors.AsType[*ResponseError](err)
	if ok && responseErr.Status == http.StatusUnprocessableEntity {
		return fmt.Errorf("%w: %w", ErrArrangementNotValid, err)
	}

	return err
}
