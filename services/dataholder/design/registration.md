# Mock data holder: Registration

This area covers how a software product registers with an SSA. [Registration management](registration-management.md) covers managing a registration and how the data holder reacts to participant statuses. The [authorisation server library](../../../pkg/authserver/design/README.md) covers client authentication and the reaction at the PAR, authorisation and token endpoints.

## Registration request

- <a id="dh-0600"></a>**DH-0600** A software product registers with `POST` to the `registration_endpoint`. The body is one compact JWT, with the content type `application/jwt`. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0601"></a>**DH-0601** When a registration request's content type is not `application/jwt`, the data holder responds with 415 and no body. ([CDS: HTTP Response Codes][cds-http-response-codes]; [Judgement: no body for a 415 response](#dh-0700))
- <a id="dh-0602"></a>**DH-0602** The data holder accepts a request JWT signed with PS256 or ES256. ([CDS: Registration Request using JWT][cds-registration-request]; [FAPI 1.0 Advanced, section 8.6][fapi-algorithms])
- <a id="dh-0603"></a>**DH-0603** A request JWT has these claims. ([CDS: Registration Request using JWT][cds-registration-request])
  - `iss`, `iat`, `exp`, `jti` and `aud`
  - `token_endpoint_auth_method` and `token_endpoint_auth_signing_alg`
  - `grant_types` and `response_types`
  - `id_token_signed_response_alg` and `authorization_signed_response_alg`
  - `software_statement`
- <a id="dh-0604"></a>**DH-0604** A request JWT's `aud` is the issuer, or a list that contains the issuer. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0605"></a>**DH-0605** A request JWT's `iss` is the SSA's `software_id`. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0606"></a>**DH-0606** The data holder refuses a request JWT whose `exp` is more than 30 seconds before the time of the request. It accepts an `exp` 10 seconds in the past and refuses one 60 seconds in the past. ([CDS: Registration Request using JWT][cds-registration-request]; [the clock leeway of the authorisation server](../../../pkg/authserver/design/client-authentication.md#auth-0251); [Judgement: a clock leeway of 30 seconds](../../../pkg/authserver/design/client-authentication.md#auth-0252))
- <a id="dh-0607"></a>**DH-0607** The data holder refuses a request JWT whose `exp` is more than 10 minutes and 30 seconds after the time of the request. The 30 seconds is the [clock leeway of the authorisation server](../../../pkg/authserver/design/client-authentication.md#auth-0251). ([Judgement: a request JWT of 10 minutes at most, with no reuse for 1 hour](#dh-0701); [Judgement: a clock leeway of 30 seconds](../../../pkg/authserver/design/client-authentication.md#auth-0252))
- <a id="dh-0608"></a>**DH-0608** The data holder refuses a request JWT whose `jti` it accepted in the last hour, from any software product. A second `POST` with the same request JWT therefore fails with `invalid_client_metadata`. ([CDS: Registration Request using JWT][cds-registration-request]; [Judgement: a request JWT of 10 minutes at most, with no reuse for 1 hour](#dh-0701))
- <a id="dh-0609"></a>**DH-0609** The data holder refuses a registration request body larger than 64 KiB. ([Judgement: a registration request of 64 KiB at most](#dh-0702))

## Validation of the SSA

- <a id="dh-0610"></a>**DH-0610** The data holder verifies the SSA signature with the key in the Register JWKS that has the SSA's `kid`. ([CDS: Registration Validation][cds-registration-validation]; [CDS: Software Statement Assertion][cds-ssa])
- <a id="dh-0611"></a>**DH-0611** The SSA algorithm is PS256. ([CDS: Software Statement Assertion][cds-ssa])
- <a id="dh-0612"></a>**DH-0612** The data holder fetches the Register JWKS from a URL in its configuration, for example the setting `REGISTER_JWKS_URL`. ([CDS: Registration Validation][cds-registration-validation])
- <a id="dh-0613"></a>**DH-0613** When connecting to the Register JWKS, the data holder trusts only the public CAs in its configuration. ([CDS: Transaction Security][cds-transaction-security])
- <a id="dh-0614"></a>**DH-0614** When the SSA has a `kid` that the data holder does not have, the data holder fetches the Register JWKS again before it refuses the SSA, at most once each second. ([Judgement: a new get of the Register JWKS for an unknown key ID](#dh-0703))
- <a id="dh-0615"></a>**DH-0615** The SSA's `iss` is `cdr-register`. ([CDS: SSA Definition][cds-ssa-definition])
- <a id="dh-0616"></a>**DH-0616** The data holder refuses an SSA whose `exp` is more than 30 seconds before the time of the request. It accepts an SSA that expired 10 seconds before the request. ([CDS: SSA Definition][cds-ssa-definition]; [the clock leeway of the authorisation server](../../../pkg/authserver/design/client-authentication.md#auth-0251); [Judgement: a clock leeway of 30 seconds](../../../pkg/authserver/design/client-authentication.md#auth-0252))
- <a id="dh-0617"></a>**DH-0617** The SSA has every claim that the SSA definition marks as required. The data holder refuses an SSA with no `revocation_uri`, for example. ([CDS: SSA Definition][cds-ssa-definition])
- <a id="dh-0618"></a>**DH-0618** The SSA's `software_roles` is `data-recipient-software-product`. ([CDS: SSA Definition][cds-ssa-definition])
- <a id="dh-0619"></a>**DH-0619** The SSA's `jwks_uri` is an `https` URL, and the data holder refuses an SSA whose `jwks_uri` is not. ([CDS: Transaction Security][cds-transaction-security]; [CDR Support: Egress policy for calls from DH to ADRs][support-egress])
- <a id="dh-0620"></a>**DH-0620** The data holder refuses an SSA whose `jti` it accepted before, with 400 and `invalid_software_statement`. It keeps the `jti` until 30 seconds after the SSA's `exp`, the end of the [clock leeway](#dh-0616). A `PUT` with the registration's own SSA gets this refusal. ([CDS: SSA Definition][cds-ssa-definition]; [Judgement: one use of each SSA, until it expires](#dh-0704))
- <a id="dh-0621"></a>**DH-0621** At registration, the data holder refuses only a software product whose status is REMOVED. A software product that is INACTIVE, or has no status at the data holder, can register. ([CDS: Data Holder Responsibilities][cds-dh-responsibilities]; [Judgement: only the status REMOVED stops a registration](#dh-0705))

## Validation of the request

- <a id="dh-0622"></a>**DH-0622** The data holder verifies the request JWT's signature with the keys at the SSA's `jwks_uri`. ([CDS: Registration Validation][cds-registration-validation])
- <a id="dh-0623"></a>**DH-0623** The data holder connects to the `jwks_uri` on any host and trusts only the public CAs in its configuration for that connection. It has no allowlist of data recipient hosts. ([CDR Support: Egress policy for calls from DH to ADRs][support-egress]; [CDS: Transaction Security][cds-transaction-security])
- <a id="dh-0624"></a>**DH-0624** The `token_endpoint_auth_method` is `private_key_jwt`. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0625"></a>**DH-0625** The `token_endpoint_auth_signing_alg` and the `request_object_signing_alg` are `PS256` or `ES256`. ([CDS: Registration Request using JWT][cds-registration-request]; [Judgement: the server signs with PS256 and accepts PS256 or ES256](../../../pkg/authserver/design/configuration.md#auth-0013))
- <a id="dh-0626"></a>**DH-0626** The `id_token_signed_response_alg` and the `authorization_signed_response_alg` are `PS256`. ([CDS: Registration Request using JWT][cds-registration-request]; [Judgement: the server signs with PS256 and accepts PS256 or ES256](../../../pkg/authserver/design/configuration.md#auth-0013))
- <a id="dh-0627"></a>**DH-0627** When the request has an `application_type`, it is `web`. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0628"></a>**DH-0628** Each value of `grant_types` is `client_credentials`, `authorization_code` or `refresh_token`. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0629"></a>**DH-0629** The `response_types` contains `code`. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0630"></a>**DH-0630** The data holder registers only the response type `code`, even when the request has `code id_token`. ([CDS: Registration Request using JWT][cds-registration-request]; [Judgement: only code in response_types](#dh-0706))
- <a id="dh-0631"></a>**DH-0631** When the request has `redirect_uris`, each value is in the SSA's `redirect_uris`. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0632"></a>**DH-0632** The data holder permits one registration per `software_id`. ([CDS: Registration Validation][cds-registration-validation])

## Validation of the sector identifier

- <a id="dh-2630"></a>**DH-2630** When the SSA has a `sector_identifier_uri`, the data holder fetches its document on each `POST` and `PUT`, after it verifies the SSA and the request JWT. ([CDR Support: Guidance on Dynamic Client Registration][support-dcr]; [OpenID Connect Registration, section 5][oidc-registration-sector])
- <a id="dh-2631"></a>**DH-2631** A `sector_identifier_uri` is an `https` URL, or the data holder refuses the SSA. ([OpenID Connect Registration, section 5][oidc-registration-sector])
- <a id="dh-2632"></a>**DH-2632** The data holder connects to the `sector_identifier_uri` under the same rules as the [connection to the `jwks_uri`](#dh-0623). ([CDR Support: Egress policy for calls from DH to ADRs][support-egress])
- <a id="dh-2633"></a>**DH-2633** The document is one JSON array of redirect URIs, 1 MiB at most. ([OpenID Connect Registration, section 5][oidc-registration-sector]; [Judgement: a sector identifier document of 1 MiB at most](#dh-2638))
- <a id="dh-2634"></a>**DH-2634** Each value of the registration's `redirect_uris` is in the document. ([OpenID Connect Registration, section 5][oidc-registration-sector]; [CDR Support: Guidance on Dynamic Client Registration][support-dcr])

## Registration values

- <a id="dh-0633"></a>**DH-0633** The data holder issues a new client ID for each registration. The client ID is a random RFC 4122 UUID, and it is not the `software_id`. ([CDS: Registration Response][cds-registration-response])
- <a id="dh-0634"></a>**DH-0634** The data holder never reissues the client ID of a deleted registration. ([CDR Support: Status of consent when an ADR Software Product is "Removed"][support-removed])
- <a id="dh-0635"></a>**DH-0635** The registration takes these values from the SSA. ([CDS: Registration Response][cds-registration-response]; [RFC 7591, section 2.3][rfc7591-software-statement])
  - `client_name`, `client_description`, `client_uri` and `logo_uri`
  - `org_id` and `org_name`
  - `redirect_uris`, `jwks_uri`, `revocation_uri` and `recipient_base_uri`
  - `software_id`, `software_roles` and `scope`
  - `legal_entity_id`, `legal_entity_name`, `sector_identifier_uri`, `tos_uri` and `policy_uri`, when the SSA has them
- <a id="dh-0636"></a>**DH-0636** A request claim that shares its name with a value from the SSA has no effect, except `redirect_uris`. A `client_name` in the request, for example, does not change the registration's `client_name`. ([RFC 7591, section 2.3][rfc7591-software-statement])
- <a id="dh-0638"></a>**DH-0638** The registration's `scope` has the SSA's scopes that the data holder supports, in the SSA's order. ([CDS: Registration Validation][cds-registration-validation])
- <a id="dh-0639"></a>**DH-0639** The registration's `redirect_uris` are the request's. When the request has none, they are the SSA's. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0640"></a>**DH-0640** When the request has no `request_object_signing_alg`, the registration has `PS256`. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0641"></a>**DH-0641** When the request has no `application_type`, the registration has `web`. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="dh-0642"></a>**DH-0642** The data holder ignores, without error, every request claim that it does not support. It ignores the claims for encrypting ID tokens and authorisation responses, for example. ([CDS: Dynamic Client Registration endpoints][cds-dcr-endpoints]; [Judgement: no encryption of ID tokens or authorisation responses](../../../pkg/authserver/design/configuration.md#auth-0017))

## Registration response

- <a id="dh-0643"></a>**DH-0643** A successful registration returns 201 with the registration as `application/json`. ([CDS: Registration Response][cds-registration-response]; [RFC 7591, section 3.2.1][rfc7591-response])
- <a id="dh-0644"></a>**DH-0644** The response has `client_id`, `client_id_issued_at` and every value of the registration. ([CDS: Registration Response][cds-registration-response])
- <a id="dh-0645"></a>**DH-0645** The response's `software_statement` is the request's SSA, unchanged. ([CDS: Registration Response][cds-registration-response])
- <a id="dh-0646"></a>**DH-0646** The response omits every claim that the data holder ignored. ([CDS: Registration Response][cds-registration-response])
- <a id="dh-0647"></a>**DH-0647** The response has no `registration_access_token` and no `registration_client_uri`. ([CDS: RegistrationProperties][cds-schema-registration-properties])

## Registration errors

- <a id="dh-0648"></a>**DH-0648** When a registration request is not valid, the data holder responds with 400 and an `application/json` body with the members `error` and `error_description`. ([CDS: Registration Errors][cds-registration-errors]; [RFC 7591, section 3.2.2][rfc7591-errors])
- <a id="dh-0649"></a>**DH-0649** The `error_description` names the failing claim or rule, for example "the SSA has no revocation_uri". ([CDS: Registration Errors][cds-registration-errors])

The data holder uses these `error` values.

| ID | Condition | `error` | Source |
|---|---|---|---|
| <a id="dh-0650"></a>**DH-0650** | The SSA is absent or not a JWT, its signature is not valid, its `kid` is not in the Register JWKS, it is expired, or one of its claims is absent or not valid | `invalid_software_statement` | [CDS: Registration Errors][cds-registration-errors]; [Judgement: invalid_software_statement for a fault in the SSA and for a duplicate](#dh-0708) |
| <a id="dh-0651"></a>**DH-0651** | The SSA's `software_id` already has a registration | `invalid_software_statement` | [CDS: Registration Errors][cds-registration-errors]; [Judgement: invalid_software_statement for a fault in the SSA and for a duplicate](#dh-0708) |
| <a id="dh-0652"></a>**DH-0652** | A value of `redirect_uris` is not in the SSA | `invalid_redirect_uri` | [CDS: Registration Errors][cds-registration-errors]; [Judgement: invalid_software_statement for a fault in the SSA and for a duplicate](#dh-0708) |
| <a id="dh-0653"></a>**DH-0653** | The body is not a JWT or is larger than 64 KiB, the request JWT has an invalid signature, `aud`, `iss`, `exp`, `jti` or client metadata value, or a required claim is absent | `invalid_client_metadata` | [CDS: Registration Errors][cds-registration-errors]; [Judgement: invalid_software_statement for a fault in the SSA and for a duplicate](#dh-0708) |
| <a id="dh-0654"></a>**DH-0654** | The data holder cannot fetch the keys at the SSA's `jwks_uri` | `invalid_client_metadata` | [CDS: Registration Errors][cds-registration-errors]; [Judgement: invalid_software_statement for a fault in the SSA and for a duplicate](#dh-0708) |
| <a id="dh-2635"></a>**DH-2635** | The data holder cannot fetch the document at the `sector_identifier_uri`, or the document is not a JSON array of strings | `invalid_client_metadata` | [CDR Support: Guidance on Dynamic Client Registration][support-dcr]; [Judgement: the error codes of the sector identifier check](#dh-2637) |
| <a id="dh-2636"></a>**DH-2636** | A value in `redirect_uris` is not in the document at the `sector_identifier_uri` | `invalid_redirect_uri` | [OpenID Connect Registration, section 5][oidc-registration-sector]; [Judgement: the error codes of the sector identifier check](#dh-2637) |

- <a id="dh-0655"></a>**DH-0655** The data holder uses the error `unapproved_software_statement` only for [a software product that is REMOVED](registration-management.md#dh-0693). ([RFC 7591, section 3.2.2][rfc7591-errors]; [Judgement: unapproved_software_statement only for a REMOVED software product](#dh-0709))
- <a id="dh-0656"></a>**DH-0656** When the data holder cannot fetch the Register JWKS, it responds with 500 and the error `server_error`. ([RFC 7591, section 3.2.2][rfc7591-errors]; [Judgement: server_error when the Register JWKS is not available](#dh-0710))

## Judgements

### <a id="dh-0700"></a>DH-0700 No body for a 415 response

- Kind: choice
- Basis: Step 3.3. The CDS specifies the status code for an unsupported media type, and no body for it ([CDS: HTTP Response Codes][cds-http-response-codes]).
- Reason: No RFC 7591 registration error code fits the condition, and the status code is enough for a client.

### <a id="dh-0701"></a>DH-0701 A request JWT of 10 minutes at most, with no reuse for 1 hour

- Kind: choice
- Basis: Step 3.3. The CDS says only that the `jti` prevents reuse of the token, and sets no lifetime ([CDS: Registration Request using JWT][cds-registration-request]).
- Reason: A short limit keeps the window for a stolen request small. A request is never valid for longer than 10 minutes, so remembering it for 1 hour adds nothing. The [authorisation server library uses the same limit for a client assertion](../../../pkg/authserver/design/client-authentication.md#auth-0033).

### <a id="dh-0702"></a>DH-0702 A registration request of 64 KiB at most

- Kind: choice
- Basis: Step 3.3. The CDS sets no size limit for a registration request ([CDS: Registration Request using JWT][cds-registration-request]).
- Reason: An SSA and the client metadata total a few kilobytes. A limit protects the data holder from a large body.

### <a id="dh-0703"></a>DH-0703 A new get of the Register JWKS for an unknown key ID

- Kind: choice
- Basis: Step 3.3. The CDS requires checking the SSA signature against the Register JWKS and has no cache rule for it ([CDS: Registration Validation][cds-registration-validation]).
- Reason: The Register can change its key, and registration must keep working then without a restart of the data holder. The limit stops an SSA with an invented `kid` from triggering a call to the Register on every request. The Register publishes a new key before it signs with it, so a JWKS fetched after that time contains the key.

### <a id="dh-0704"></a>DH-0704 One use of each SSA, until it expires

- Kind: choice
- Basis: Step 1. The SSA definition says that the `jti` is "used to prevent reuse of the SSA", and sets no time limit or error code for reuse ([CDS: SSA Definition][cds-ssa-definition]).
- Reason: The data holder refuses an expired SSA, so it keeps each `jti` only until the SSA expires, plus the clock leeway. A software product gets a new SSA from the Register for each registration request, including a `PUT`. With one use per SSA, each registration request shows a recent approval by the Register.

### <a id="dh-0705"></a>DH-0705 Only the status REMOVED stops a registration

- Kind: choice
- Basis: Step 2. The CDS says that the statuses "SHOULD be referenced" for registration management, and specifies no response for a registration request ([CDS: Data Holder Responsibilities][cds-dh-responsibilities]). ACCC guidance says that the status REMOVED is final, and that the client ID of a REMOVED software product "cannot be reactivated" ([CDR Support: Status of consent when an ADR Software Product is "Removed"][support-removed]).
- Reason: An SSA stays valid after the Register changes the status, so only a check at the data holder stops a REMOVED software product from registering again. An INACTIVE software product can become ACTIVE again, and the [reaction to participant statuses](registration-management.md#dh-0694) stops its sharing. Because no registration can occur after REMOVED, cleaning up when the status changes to REMOVED is enough.

### <a id="dh-0706"></a>DH-0706 Only code in response_types

- Kind: choice
- Basis: Step 3.2. The CDS schema lists `code id_token`, but data recipients use only `code` ([CDS: Registration Request using JWT][cds-registration-request]). An authorisation server can replace a requested value ([RFC 7591, section 2][rfc7591-metadata]).
- Reason: A data recipient that sends the two values can still register. The response shows what is registered.

### <a id="dh-0708"></a>DH-0708 invalid_software_statement for a fault in the SSA and for a duplicate

- Kind: choice
- Basis: Step 3.2. The CDS lists the four RFC 7591 codes and no table of conditions ([CDS: Registration Errors][cds-registration-errors]). For a duplicate registration, the CDS requires 400 without naming a code. Its non-normative example uses `invalid_software_statement`.
- Reason: A fault in the SSA produces `invalid_software_statement`, and so does a duplicate, because the `software_id` comes from the SSA. A redirect URI that is not in the SSA produces `invalid_redirect_uri`. Every other fault in the request produces `invalid_client_metadata`.

### <a id="dh-0709"></a>DH-0709 unapproved_software_statement only for a REMOVED software product

- Kind: choice
- Basis: Step 3.2. The CDS lists the four RFC 7591 codes and states no condition for `unapproved_software_statement` ([CDS: Registration Errors][cds-registration-errors]). RFC 7591 uses it for an SSA that the authorisation server does not approve ([RFC 7591, section 3.2.2][rfc7591-errors]).
- Reason: A REMOVED software product's SSA has a valid signature and valid claims, so `invalid_software_statement` would be wrong. The data holder does not approve it, because the status REMOVED is final, and it approves every other valid SSA from the Register.

### <a id="dh-0710"></a>DH-0710 server_error when the Register JWKS is not available

- Kind: choice
- Basis: Step 3.2. RFC 7591 has no error code for a fault outside the request ([RFC 7591, section 3.2.2][rfc7591-errors]).
- Reason: The request is not the cause, so a 400 code would be wrong. `server_error` with 500 is the usual OAuth 2.0 response for a server fault.

### <a id="dh-2637"></a>DH-2637 The error codes of the sector identifier check

- Kind: choice
- Basis: Step 3.2. OpenID Connect ([section 5][oidc-registration-sector]) and the ACCC ([CDR Support: Guidance on Dynamic Client Registration][support-dcr]) say that the registration fails, but name no error code. RFC 7591 defines `invalid_redirect_uri` and `invalid_client_metadata` ([section 3.2.2][rfc7591-errors]).
- Reason: The codes match those for a redirect URI that is not in the SSA and for a `jwks_uri` that the data holder cannot fetch, so the code tells the data recipient which value to correct.

### <a id="dh-2638"></a>DH-2638 A sector identifier document of 1 MiB at most

- Kind: choice
- Basis: Step 3.3. OpenID Connect sets no size limit ([section 5][oidc-registration-sector]).
- Reason: The data holder does not control the host. The limit equals the one for a software product JWKS and is much larger than a list of redirect URIs.

[cds-registration-request]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#registration-request-using-jwt
[cds-registration-validation]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#registration-validation
[cds-registration-response]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#registration-response
[cds-registration-errors]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#registration-errors
[cds-schema-registration-properties]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-dynamic-client-registration-api_schemas_tocSregistrationproperties
[cds-http-response-codes]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#http-response-codes
[cds-dcr-endpoints]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#dynamic-client-registration-endpoints
[cds-ssa]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#software-statement-assertion-ssa
[cds-ssa-definition]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#ssa-definition
[cds-transaction-security]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#transaction-security
[cds-dh-responsibilities]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-holder-responsibilities
[support-dcr]: https://cdr-support.zendesk.com/hc/en-us/articles/6828251436431
[support-egress]: https://cdr-support.zendesk.com/hc/en-us/articles/4403543156751
[support-removed]: https://cdr-support.zendesk.com/hc/en-us/articles/900001657906
[fapi-algorithms]: https://openid.net/specs/openid-financial-api-part-2-1_0.html#algorithm-considerations
[oidc-registration-sector]: https://openid.net/specs/openid-connect-registration-1_0.html#SectorIdentifierValidation
[rfc7591-metadata]: https://www.rfc-editor.org/rfc/rfc7591#section-2
[rfc7591-software-statement]: https://www.rfc-editor.org/rfc/rfc7591#section-2.3
[rfc7591-response]: https://www.rfc-editor.org/rfc/rfc7591#section-3.2.1
[rfc7591-errors]: https://www.rfc-editor.org/rfc/rfc7591#section-3.2.2
