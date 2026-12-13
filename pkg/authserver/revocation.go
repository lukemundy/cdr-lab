package authserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/luikyv/go-oidc/pkg/goidc"
)

// RevokedTokenStore stores the ID of each revoked access token. It can forget an ID after expiresAt, when the token is
// no longer valid.
type RevokedTokenStore interface {
	RevokeToken(ctx context.Context, id string, expiresAt time.Time) error
	TokenRevoked(ctx context.Context, id string) (bool, error)
}

var unauthorizedClient = []byte(`{"error":"unauthorized_client"}`)

type revokingClientKey struct{}

// revokingClient carries the authenticated client from the library, which calls allowRevocation after client
// authentication and before it revokes the token.
type revokingClient struct {
	id string
	// An error from beforeRevocation refuses the revocation, so that the token stays active for a retry.
	beforeRevocation func(clientID string) error
	err              error
}

func allowRevocation(ctx context.Context, client *goidc.Client) bool {
	revoking, ok := ctx.Value(revokingClientKey{}).(*revokingClient)
	if !ok {
		return true
	}

	revoking.id = client.ID
	if revoking.beforeRevocation != nil {
		revoking.err = revoking.beforeRevocation(client.ID)
	}

	return revoking.err == nil
}

// revocation revokes one access token, because the library can revoke an access token only with its grant. It also
// returns unauthorized_client for another client's token, where the library returns access_denied.
func (d *DataHolder) revocation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The library reads the body of a copy of r, so r has no form unless the code parses it first.
		if err := r.ParseForm(); err != nil {
			next.ServeHTTP(w, r)
			return
		}

		active, err := d.activeRefreshGrant(r.Context(), r.PostForm.Get("token"))
		if err != nil {
			slog.ErrorContext(r.Context(), "the refresh token could not be read", slog.Any("error", err))
			respond(w, http.StatusInternalServerError, nil)

			return
		}

		revoking := &revokingClient{beforeRevocation: d.refreshTokenRevoked(r.Context(), active)}
		rec := &recorder{header: http.Header{}, status: http.StatusOK}
		next.ServeHTTP(rec, r.WithContext(context.WithValue(r.Context(), revokingClientKey{}, revoking)))

		if revoking.err != nil {
			slog.ErrorContext(r.Context(), "the service could not get the revocation", slog.Any("error", revoking.err))
			respond(w, http.StatusInternalServerError, nil)

			return
		}

		var refusal tokenError
		if rec.status == http.StatusForbidden && json.Unmarshal(rec.body.Bytes(), &refusal) == nil &&
			refusal.Code == string(goidc.ErrorCodeAccessDenied) {
			respond(w, http.StatusBadRequest, unauthorizedClient)
			return
		}

		if rec.status != http.StatusOK {
			respond(w, rec.status, rec.body.Bytes())
			return
		}

		err = d.revokeAccessToken(r.Context(), r.PostForm.Get("token"), revoking.id)
		switch {
		case errors.Is(err, errOtherClient):
			respond(w, http.StatusBadRequest, unauthorizedClient)
		case err != nil:
			slog.ErrorContext(r.Context(), "the access token could not be revoked", slog.Any("error", err))
			respond(w, http.StatusInternalServerError, nil)
		default:
			respond(w, rec.status, rec.body.Bytes())
		}
	})
}

// refreshTokenRevoked tells the service the arrangement of a client's active refresh token before the library revokes
// the token, so that a retry after a failure reports the arrangement again.
func (d *DataHolder) refreshTokenRevoked(ctx context.Context, active *Grant) func(clientID string) error {
	return func(clientID string) error {
		if active == nil || active.ClientID != clientID {
			return nil
		}

		return d.cfg.Arrangements.RefreshTokenRevoked(ctx, clientID, active.ArrangementID)
	}
}

// activeRefreshGrant returns the grant of a refresh token that is neither revoked nor expired, and nil for any other
// value.
func (d *DataHolder) activeRefreshGrant(ctx context.Context, token string) (*Grant, error) {
	grant, err := d.cfg.Grants.GrantByRefreshToken(ctx, token)
	if errors.Is(err, ErrGrantNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if !grant.RevokedAt.IsZero() || !d.now().Before(grant.SharingEndsAt) {
		return nil, nil
	}

	return &grant, nil
}

var errOtherClient = errors.New("access token belongs to a different client")

// revokeAccessToken changes nothing for a value that is not an access token of the data holder.
func (d *DataHolder) revokeAccessToken(ctx context.Context, token, clientID string) error {
	claims, err := parseAccessToken(ctx, token, d.cfg.Issuer, d.cfg.SigningKeys, d.now())
	if errors.Is(err, ErrInvalidToken) {
		return nil
	}

	if err != nil {
		return err
	}

	if claims.ClientID != clientID {
		return errOtherClient
	}

	return d.cfg.RevokedTokens.RevokeToken(ctx, claims.ID, claims.ExpiresAt)
}

// respond writes to tokenHandler, which adds the headers and error codes of RFC 6749 to each response.
func respond(w http.ResponseWriter, status int, body []byte) {
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
