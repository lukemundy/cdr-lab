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

// LoadCommonSpec returns the pinned CDS common OpenAPI specification, which includes Get Status and Get Outages.
func LoadCommonSpec() (*openapi.Spec, error) {
	return openapi.Load(commonSpecJSON, basePath)
}

// LoadBankingSpec returns the pinned CDS banking OpenAPI specification, which includes Get Products and Get Product
// Detail.
func LoadBankingSpec() (*openapi.Spec, error) {
	return openapi.Load(bankingSpecJSON, basePath)
}

// LoadDCRSpec returns the pinned CDS Dynamic Client Registration OpenAPI specification. It has no base path, because a
// data holder publishes the URL of its registration endpoint in its OpenID Provider configuration.
func LoadDCRSpec() (*openapi.Spec, error) {
	return openapi.Load(dcrSpecJSON, "")
}
