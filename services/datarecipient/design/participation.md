# Mock data recipient: Participation

This area covers the data recipient's role as a CDR participant: its software product, public listener, JWKS and sector identifier document, signing keys and client certificate, calls to the Register, the list of banks and their logos, and registration with each bank. The [CDR client library](../../../pkg/cdrclient/DESIGN.md) defines the protocol of each call.

## Software product

- <a id="dr-0700"></a>**DR-0700** The instance is one software product of its brand on the Register. The setting `SOFTWARE_PRODUCT_ID` supplies its software product ID, and the setting is required and has no default. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: settings with no lab default](deployment.md#dr-0650))
- <a id="dr-0701"></a>**DR-0701** The data recipient reads the Register's base URIs from the settings `REGISTER_PUBLIC_BASE_URI` and `REGISTER_SECURE_BASE_URI`. Both are required and have no default. ([the Register's base URI at the data holder](../../dataholder/design/registration-management.md#dh-0680); [Judgement: settings with no lab default](deployment.md#dr-0650))
- <a id="dr-0702"></a>**DR-0702** The software product's redirect URI is the web app's base URI plus the path `/connect/callback`, for example `https://localhost:8585/connect/callback`. ([CDS: SSA Definition][cds-ssa-definition]; [Judgement: the redirect URI on the web app, and the JWKS on the public listener](#dr-0750))
- <a id="dr-0703"></a>**DR-0703** The software product's JWKS URI is the public listener's base URI plus the path `/jwks`. The recipient base URI is the public listener's base URI. ([CDS: SSA Definition][cds-ssa-definition]; [Judgement: the redirect URI on the web app, and the JWKS on the public listener](#dr-0750))
- <a id="dr-0730"></a>**DR-0730** The software product's sector identifier URI is the public listener's base URI plus the path `/sector-identifier.json`, for example `https://sorrel:8081/sector-identifier.json`. ([CDS: SSA Definition][cds-ssa-definition]; [Judgement: a sector identifier URI for each brand on its public listener](#dr-0756))

## Public listener

- <a id="dr-0704"></a>**DR-0704** The data recipient has a public listener with TLS and no client authentication, which serves only the JWKS, the sector identifier document and [the CDR Arrangement Revocation endpoint](arrangement-revocation.md#dr-1212). ([CDS: Use of MTLS][cds-use-of-mtls]; [CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="dr-0705"></a>**DR-0705** The public listener uses [the CDS library's TLS profile](../../../pkg/cds/DESIGN.md#cdsl-0041) and [requests no client certificate](../../../pkg/cds/DESIGN.md#cdsl-0043). ([CDS: Use of MTLS][cds-use-of-mtls])
- <a id="dr-0706"></a>**DR-0706** The public listener's server certificate comes from the deployment's public CA. The listener reads it from a certificate file and a key file and [uses a renewed certificate without a restart](../../../pkg/cds/DESIGN.md#cdsl-0089). ([CDS: Participant Endpoints][cds-participant-endpoints]; [a data holder's trust for a JWKS](../../dataholder/design/registration.md#dh-0623))
- <a id="dr-0707"></a>**DR-0707** A request to the public listener for any path other than `/jwks`, `/sector-identifier.json` and `/arrangements/revoke` gets 404 with no body. ([Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="dr-0708"></a>**DR-0708** The public listener has no `Host` allowlist and no session cookie. ([CDS: JSON Web Key Set endpoint][cds-jwks-endpoint]; [Judgement: a web app listener on a data recipient (ADR 0025)][adr-0025])
- <a id="dr-0731"></a>**DR-0731** The sector identifier document is a JSON array whose only value is [the software product's redirect URI](#dr-0702). Its response has the media type `application/json`. ([OpenID Connect Registration, section 5][oidc-registration-sector]; [Judgement: a sector identifier URI for each brand on its public listener](#dr-0756))

## Signing keys and JWKS

- <a id="dr-0709"></a>**DR-0709** The JWKS returns [the signing keys' public keys](../../../pkg/cdrclient/DESIGN.md#cdrc-0012), with `Cache-Control: no-cache`. ([CDS: JSON Web Key Set endpoint][cds-jwks-endpoint]; [Judgement: no cache lifetime for the configuration](../../../pkg/authserver/design/configuration.md#auth-0018))
- <a id="dr-0710"></a>**DR-0710** When the data recipient starts with no signing key, it creates one 2048-bit RSA signing key, and a restart keeps the signing keys. ([the signing key size](../../../pkg/cdrclient/DESIGN.md#cdrc-0011); [Judgement: a signing key that the data holder creates](../../dataholder/design/authorisation-server.md#dh-0533))
- <a id="dr-0711"></a>**DR-0711** The data recipient signs each client assertion, registration JWT and request object with [the first signing key](../../../pkg/cdrclient/DESIGN.md#cdrc-0010). ([FAPI 1.0 Advanced, section 8.6][fapi-algorithms])

## Client certificate

- <a id="dr-0712"></a>**DR-0712** The data recipient calls the mTLS endpoints of the Register and of each bank with a client certificate that the Register issued for its software product. The settings `CLIENT_TLS_CERT_FILE` and `CLIENT_TLS_KEY_FILE` name the files. ([CDS: Certificate Management][cds-cert-mgmt]; [Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="dr-0713"></a>**DR-0713** The data recipient trusts only the CDR CA bundle named in the setting `CDR_CA_BUNDLE_FILE` for an mTLS call, and only the deployment's public CAs for every other TLS call. ([trust for an mTLS call](../../../pkg/cdrclient/DESIGN.md#cdrc-0001); [trust for a TLS call](../../../pkg/cdrclient/DESIGN.md#cdrc-0002))
- <a id="dr-0714"></a>**DR-0714** The data recipient has no CDR server certificate. ([CDS: Certificate Management][cds-cert-mgmt])

## Register

- <a id="dr-0715"></a>**DR-0715** The data recipient gets its brand's accreditation number from Get Data Recipients: the accreditation number of the legal entity that holds the instance's brand ID. ([CDS: Get Data Recipients][cds-get-drs]; [Judgement: the accreditation number from the Register](#dr-0752))
- <a id="dr-0716"></a>**DR-0716** The data recipient fetches the list of banks from [Get Data Holder Brands](../../../pkg/cdrclient/DESIGN.md#cdrc-0033) at start-up and again at each interval of the setting `REGISTER_CACHE_INTERVAL`. The setting is required and has no default. ([CDS: Participant Statuses][cds-participant-statuses]; [Judgement: a cache interval of the Register in the configuration](#dr-0753))
- <a id="dr-0717"></a>**DR-0717** The data recipient fetches the accreditation number again at each interval of the list of banks. ([CDS: Participant Statuses][cds-participant-statuses]; [Judgement: a cache interval of the Register in the configuration](#dr-0753))
- <a id="dr-0718"></a>**DR-0718** When a call to the Register fails, the data recipient keeps the last list of banks and accreditation number and retries after one minute. ([CDS: Data Recipient Requirements][cds-dr-requirements])
- <a id="dr-0732"></a>**DR-0732** Until the data recipient has its first list of banks and accreditation number, it retries 5 seconds after a call to the Register fails. ([the readiness probe](../../../pkg/platform/httpserver/DESIGN.md#srv-0002); [Judgement: a short wait before the first copy of the Register](#dr-0757))
- <a id="dr-0719"></a>**DR-0719** The web app offers only banks whose brand status is `ACTIVE` and whose industries include `banking`. ([CDS: Get Data Holder Brands][cds-get-dh-brands]; [Judgement: only active banks](#dr-0754))
- <a id="dr-0720"></a>**DR-0720** The data recipient is not ready until it holds a list of banks and an accreditation number. ([the readiness probe](../../../pkg/platform/httpserver/DESIGN.md#srv-0002))

## Logos of the banks

- <a id="dr-0721"></a>**DR-0721** For each bank in the list, the data recipient fetches the logo from the brand's `logoUri` and keeps a copy. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: a copy of each bank logo on the origin of the web app](#dr-0755))
- <a id="dr-0722"></a>**DR-0722** The web app serves each copy from its own origin, so the browser receives no bank URL for a logo. ([Judgement: a copy of each bank logo on the origin of the web app](#dr-0755))
- <a id="dr-0723"></a>**DR-0723** The data recipient keeps a logo only when it is an SVG or a PNG of 256 KiB or less. Otherwise the web app shows the brand name's initial in its place. ([Judgement: a copy of each bank logo on the origin of the web app](#dr-0755))
- <a id="dr-0724"></a>**DR-0724** A logo copy's response has its media type, `X-Content-Type-Options: nosniff` and `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox`. ([OWASP: File Upload Cheat Sheet][owasp-file-upload]; [Judgement: a copy of each bank logo on the origin of the web app](#dr-0755))
- <a id="dr-1153"></a>**DR-1153** In [a dark brand](../../../web/packages/ui/design/tokens-and-brands.md#ui-0037), the web app shows each bank logo on a white plate with the brand's small radius. ([a bank logo on white](../../../web/packages/ui/design/consumer-pages.md#ui-0363); [Judgement: a white plate for a bank logo in a dark brand](#dr-1154))

## Registration with a bank

- <a id="dr-0725"></a>**DR-0725** After each update of the list of banks, the data recipient [registers its software product](../../../pkg/cdrclient/DESIGN.md#cdrc-0040) with each bank in the list that it has no registration with, using a new SSA, so it registers before the first authorisation flow at a bank. ([CDS: Registration Request using JWT][cds-registration-request]; [CDS: Get Software Statement Assertion][cds-get-ssa]; [Judgement: a registration with each bank after each update of the list](#dr-0758))
- <a id="dr-0726"></a>**DR-0726** The data recipient stores each registration's client ID with the bank's brand ID, and uses the registration for every later flow at that bank. ([CDS: Registration Response][cds-registration-response])
- <a id="dr-0727"></a>**DR-0727** Two flows that start at the same time at a bank with no registration create one registration. ([one registration for each software product](../../dataholder/design/registration.md#dh-0632))
- <a id="dr-0728"></a>**DR-0728** The registration request lists the software product's redirect URI as its only redirect URI. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dr-0729"></a>**DR-0729** When a registration fails, the web app says that the bank cannot be connected now, and the member can try again later. The data recipient stores no registration, and the consent's stream records an authorisation flow without authorisation. ([CDS: Registration Errors][cds-registration-errors]; [a consent's facts](consent.md#dr-0831))

## Judgements

### <a id="dr-0750"></a>DR-0750 The redirect URI on the web app, and the JWKS on the public listener

- Kind: choice
- Basis: Step 3.3. The SSA carries the redirect URIs, the JWKS URI and the recipient base URI as separate values ([CDS: SSA Definition][cds-ssa-definition]). The browser follows only the redirect URI. A data holder fetches the JWKS and later sends notices to the recipient base URI.
- Reason: The redirect URI goes to the web app, which holds the member's session. The JWKS and the notices are on a listener with no cookie and no catch-all route, as ADR 0025 requires, so each URI can be on a host that its client reaches.

### <a id="dr-0752"></a>DR-0752 The accreditation number from the Register

- Kind: choice
- Basis: Step 3.3. The Register supplies the accreditation number of each data recipient legal entity ([CDS: Get Data Recipients][cds-get-drs]). The consent page shows it ([CDR Rules][cdr-rules], rule 4.11(3)(b)).
- Reason: A single source cannot disagree with the Register. A setting or a brand directory field would be a second copy that a lab user must keep in step.

### <a id="dr-0753"></a>DR-0753 A cache interval of the Register in the configuration

- Kind: choice
- Basis: Step 1. Data recipients keep a copy of the participant data that they use and refresh it with a slow poll. The CDS recommends 6 hours for Get Data Holder Brands and for the rest of the Get Data Recipients data ([CDS: Participant Statuses][cds-participant-statuses]).
- Reason: A lab user who adds a bank wants to see it within minutes. A setting with no default lets the lab use a short interval and any other deployment use the CDS value.

### <a id="dr-0754"></a>DR-0754 Only active banks

- Kind: choice
- Basis: Step 3.1. Get Data Holder Brands returns each brand's status and industries ([CDS: Get Data Holder Brands][cds-get-dh-brands]). A brand that is not active cannot be connected by a consumer.
- Reason: A bank that cannot complete a flow would show the member an error after the consent, so the web app does not offer it.

### <a id="dr-0755"></a>DR-0755 A copy of each bank logo on the origin of the web app

- Kind: choice
- Basis: Step 3.2. The CDS defines each brand's `logoUri` and sets no rule for its use ([CDS: Register API schemas][cds-register-schemas]). In the lab, the logo is on a bank host that a browser on the host machine cannot reach.
- Reason: A copy shows the logo in every deployment and keeps the web app's Content Security Policy restricted to its own origin. An SVG can contain a script, so the copy carries a policy that blocks every script when a browser opens it directly.

### <a id="dr-0756"></a>DR-0756 A sector identifier URI for each brand on its public listener

- Kind: choice
- Basis: Step 3.1. A data holder issues each consumer a pairwise `sub`. It uses the `sector_identifier_uri` when the client supplies one during registration ([CDS: Sub Claim][cds-sub-claim]). The `sector_identifier_uri` is optional ([CDS: SSA Definition][cds-ssa-definition]). Without a `sector_identifier_uri`, the sector identifier is the redirect URI's host, without the port ([OpenID Connect Core, section 8.1][oidc-core-pairwise]).
- Reason: In the lab, the two preset brands' redirect URIs are both on `localhost`, so a bank would give the same `sub` to one consumer in two legal entities. A sector identifier URI on the public listener's host gives each brand its own sector identifier in every deployment. A reference implementation then does not reveal a link between two organisations that a pairwise identifier prevents.

### <a id="dr-0757"></a>DR-0757 A short wait before the first copy of the Register

- Kind: choice
- Basis: Step 3.3. The data recipient is not ready before its first copy of the Register ([the data recipient's readiness](#dr-0720)). The Register fetches the software product's JWKS at each token request ([the software product's JWKS at the Register](../../register/design/authorisation-server.md#reg-0454)), so the first call can fail while the data recipient's public listener starts.
- Reason: A 1-minute wait after the first failure would make every lab start 1 minute longer. A 5-second wait before the first copy costs a few calls to the Register, and only at start-up.

### <a id="dr-0758"></a>DR-0758 A registration with each bank after each update of the list

- Kind: choice
- Basis: Step 3.3. A software product registers with a data holder before its first authorisation flow at that data holder ([CDS: Registration Request using JWT][cds-registration-request]). The CDS sets no time for the registration.
- Reason: Registering before a member picks a bank removes a wait from the first flow, and an engineer sees the registration with each lab bank after the start. A bank that refuses gets a retry at the next update, so a bank that starts later gets its registration without a restart.

### <a id="dr-1154"></a>DR-1154 A white plate for a bank logo in a dark brand

- Kind: choice
- Basis: Step 3.3. The Register supplies one logo file for each bank brand, and a bank's logo is legible on its brand colour and on white ([a bank logo on white](../../../web/packages/ui/design/consumer-pages.md#ui-0363)). A dark brand's surfaces are dark ([a dark brand](../../../web/packages/ui/design/tokens-and-brands.md#ui-0037)), and a logo with dark parts is not legible on them.
- Reason: A white plate gives each bank logo the background that the bank's logo rule promises, without changing the bank's file. A light brand needs no plate, because its surfaces are near white.

[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[adr-0032]: ../../../docs/adr/0032-issue-each-cdr-certificate-of-a-deployment-through-the-register-and-renew-it-with-no-manual-step.md
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-arrangement-revocation]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-arrangement-revocation-endpoint
[cds-cert-mgmt]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#certificate-management
[cds-dr-requirements]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-recipient-requirements
[cds-get-dh-brands]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api_get-data-holder-brands
[cds-get-drs]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api_get-data-recipients
[cds-get-ssa]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api_get-software-statement-assertion-ssa
[cds-jwks-endpoint]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#json-web-key-set-endpoint
[cds-participant-endpoints]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#participant-endpoints
[cds-participant-statuses]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#participant-statuses
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[cds-registration-errors]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#registration-errors
[cds-registration-request]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#registration-request-using-jwt
[cds-registration-response]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#registration-response
[cds-ssa-definition]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#ssa-definition
[cds-sub-claim]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#sub-claim
[cds-use-of-mtls]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#use-of-mtls
[fapi-algorithms]: https://openid.net/specs/openid-financial-api-part-2-1_0.html#algorithm-considerations
[oidc-core-pairwise]: https://openid.net/specs/openid-connect-core-1_0.html#PairwiseAlg
[oidc-registration-sector]: https://openid.net/specs/openid-connect-registration-1_0.html#SectorIdentifierValidation
[owasp-file-upload]: https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html
