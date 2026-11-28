package cdrclient

import (
	"context"
	"net/http"
)

var NewWithTelemetryAndClock = newClient

const (
	CallTimeout     = callTimeout
	MaxResponseBody = maxResponseBody
)

func (c *Client) HTTPClients() (mutual, public *http.Client) { return c.mutual, c.public }

func (c *Client) SoftwareStatement(ctx context.Context) (string, error) {
	return c.softwareStatement(ctx)
}
