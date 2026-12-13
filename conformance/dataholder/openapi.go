// Package dataholder holds the black-box tests of a deployed data holder brand.
package dataholder

import (
	_ "embed"

	"github.com/lukemundy/cdr-lab/pkg/openapi"
)

//go:embed spec/cds_common.json
var commonSpecJSON []byte

//go:embed spec/cds_banking.json
var bankingSpecJSON []byte

//go:embed spec/cds_dcr.json
var dcrSpecJSON []byte

// The CDS defines the specification paths below this path of the brand's base URI.
const basePath = "/cds-au/v1"

func LoadCommonSpec() (*openapi.Spec, error) {
	return openapi.Load(commonSpecJSON, basePath)
}

func LoadBankingSpec() (*openapi.Spec, error) {
	return openapi.Load(bankingSpecJSON, basePath)
}

// LoadDCRSpec has no base path, because a data holder publishes the URL of its registration endpoint in its OpenID
// Provider configuration.
func LoadDCRSpec() (*openapi.Spec, error) {
	return openapi.Load(dcrSpecJSON, "")
}
