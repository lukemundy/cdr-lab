// Command datarecipient runs one brand of the mock data recipient.
//
// Usage:
//
//	datarecipient [serve]   serve the web app, the public listener and the health probes on the internal listener
//	datarecipient migrate   apply the database migrations, then stop
//
// Each subcommand reads the database connection from the libpq variables (PG*), and the telemetry settings from the
// OpenTelemetry variables (OTEL_*). DATABASE_MIGRATE_ON_START is optional.
//
// serve needs exactly one of these settings, which selects the brand:
//
//	DATA_RECIPIENT_BRAND       the name of a preset brand of the data recipient
//	DATA_RECIPIENT_BRAND_DIR   the path of a brand directory (services/datarecipient/brands/README.md)
//
// serve also needs these settings:
//
//	DATA_RECIPIENT_BRAND_ID                       the dataRecipientBrandId, which names the session cookie
//	WEB_APP_BASE_URI                              the base URI that browsers use for the web app
//	WEB_APP_ALLOWED_HOSTS                         the Host header values of the web app
//	WEB_APP_TLS_CERT_FILE, WEB_APP_TLS_KEY_FILE   the certificate and key of the web app, from the public CA
//	SMTP_ADDRESS, MAIL_FROM                       the SMTP server and the sender address of the emails
//	CDR_CONTACT_EMAIL                             the address for a withdrawal and for a request for copies of records
//	SOFTWARE_PRODUCT_ID                           the software product of the instance on the Register
//	REGISTER_PUBLIC_BASE_URI                      the base URI of the public APIs of the Register
//	REGISTER_SECURE_BASE_URI                      the base URI of the secure APIs of the Register
//	REGISTER_CACHE_INTERVAL                       the interval of the copy of the banks and the accreditation number
//	CLIENT_TLS_CERT_FILE, CLIENT_TLS_KEY_FILE     the client certificate and key that the Register issued
//	CDR_CA_BUNDLE_FILE                            the CA bundle of the CDR CA
//	PUBLIC_TLS_CERT_FILE, PUBLIC_TLS_KEY_FILE     the certificate and key of the public listener, from the public CA
//
// SSL_CERT_FILE is optional. It gives the public CAs that the data recipient trusts, instead of the system roots.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/lukemundy/cdr-lab/pkg/platform/lifecycle"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/root"
)

func main() {
	if err := lifecycle.Run(
		context.Background(),
		func(ctx context.Context) error { return root.Run(ctx, os.Args[1:]) },
	); err != nil {
		slog.Error("data recipient stopped with error", "error", err)
		os.Exit(1)
	}
}
