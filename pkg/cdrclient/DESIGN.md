# CDR client library

The CDR client library implements a software product's calls to the Register and to data holders, as the CDS security profile specifies them. It fetches an SSA and the data holder brands from the Register, registers with a data holder, starts an authorisation flow with PAR, validates the authorisation response and the ID token, obtains and refreshes tokens, and calls the resource APIs with the CDS headers. The mock data recipient uses it. The library handles the protocol, and the service supplies the keys, certificates, storage and decisions.

## Context

```mermaid
flowchart LR
  service["Software product<br>[External system]"]
  library["CDR client library<br>[System]"]
  register["CDR Register<br>[External system]"]
  holder["Data holder<br>[External system]"]

  service -- "Supplies the keys, certificates and requests<br>Go calls" --> library
  library -- "Fetches tokens, SSAs and data holder brands<br>HTTPS with mTLS" --> register
  library -- "Registers, pushes requests, fetches tokens and CDR data<br>HTTPS with mTLS" --> holder
  library -- "Fetches the configuration and the JWKS<br>HTTPS" --> holder

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class library system
  class service,register,holder external
```

## Library specifications

| Library | Specification |
|---|---|
| `pkg/authserver` | [Authorisation server library](../authserver/design/README.md) |
| `pkg/cds` | [CDS HTTP library](../cds/DESIGN.md) |

## Goals

- One implementation of the data recipient side of the CDS security profile, shared by every lab component that acts as a software product.
- Each call uses the transport, client authentication and headers that the CDS requires, with no extra code in the service.
- Each response that the library accepts is valid under the CDS. For example, the library refuses an authorisation response with an invalid signature.

## Non-goals

- The endpoints that a software product serves: the JWKS and the CDR Arrangement Revocation endpoint. The service serves them, and the library provides only the JWKS document.
- Self-signed JWT client authentication of a data holder that calls a software product. The specification of the service that serves the CDR Arrangement Revocation endpoint covers it, for example [the data recipient](../../services/datarecipient/design/arrangement-revocation.md). The library supplies each data holder brand's `authDetails` and the SSA's `recipient_base_uri` for it.
- Updating and deleting a registration, token introspection and token revocation.
- The conformance suite, which keeps its own client code. A later change can move the suite to the library.
- Storing the tokens, registrations and keys. The service stores them.

## Transport

- <a id="cdrc-0001"></a>**CDRC-0001** Each call to an mTLS endpoint of the Register or of a data holder uses the client certificate that the service supplies, and trusts only the CDR CA bundle that the service supplies. ([CDS: Use of MTLS][cds-use-of-mtls]; [CDS: Certificate Trust Model][cds-cert-trust-model])
- <a id="cdrc-0002"></a>**CDRC-0002** Each call to a TLS endpoint that does not use mTLS sends no client certificate and trusts only the public CAs that the service supplies. A data holder's OpenID Provider configuration endpoint is one example. ([CDS: Use of MTLS][cds-use-of-mtls]; [CDS: Participant Endpoints][cds-participant-endpoints])
- <a id="cdrc-0003"></a>**CDRC-0003** Each call uses TLS 1.2 or TLS 1.3. With TLS 1.2, the library offers only the cipher suites in [the CDS library's TLS profile](../cds/DESIGN.md#cdsl-0042). ([CDS: Ciphers][cds-ciphers])
- <a id="cdrc-0004"></a>**CDRC-0004** When the client certificate's certificate file or key file changes, the library uses the new certificate for each new connection within 1 minute, without a restart. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="cdrc-0005"></a>**CDRC-0005** The library does not follow an HTTP redirect in a response from the Register or a data holder. It reports the redirect to the service as an error. ([Judgement: no redirect from a CDR endpoint](#cdrc-0050))
- <a id="cdrc-0006"></a>**CDRC-0006** Performance: each call stops after 30 seconds, unless the service sets a shorter limit. ([Judgement: limits of 30 seconds and 10 MiB for each call](#cdrc-0051))
- <a id="cdrc-0007"></a>**CDRC-0007** The library reads a response body of at most 10 MiB and refuses a larger body. ([Judgement: limits of 30 seconds and 10 MiB for each call](#cdrc-0051))
- <a id="cdrc-0091"></a>**CDRC-0091** Each call to the Register or to a data holder carries an `x-fapi-interaction-id` that is a new random RFC 4122 UUID. ([CDS: HTTP Headers][cds-http-headers]; [Judgement: a new interaction ID for each call](#cdrc-0055))

## Keys and client authentication

- <a id="cdrc-0010"></a>**CDRC-0010** The library signs each JWT with PS256 and the first signing key that the service supplies. The JWT header carries the key's `kid`. ([FAPI 1.0 Advanced, section 8.6][fapi-algorithms]; [the first key of the list signs](../authserver/design/configuration.md#auth-0010))
- <a id="cdrc-0011"></a>**CDRC-0011** The library refuses a signing key unless it is an RSA key of 2048 bits or longer. ([FAPI 1.0 Advanced, section 8.6][fapi-algorithms])
- <a id="cdrc-0012"></a>**CDRC-0012** The library's JWKS document contains the public key of each signing key that the service supplies, and no private key. Each key contains the JWK members `alg`, `e`, `key_ops`, `kid`, `kty` and `n`. ([CDS: JSON Web Key Set endpoint][cds-jwks-endpoint]; [CDS: JWK][cds-schema-jwk])
- <a id="cdrc-0013"></a>**CDRC-0013** The library refuses two signing keys with the same `kid`. ([CDS: JSON Web Key Set endpoint][cds-jwks-endpoint])
- <a id="cdrc-0014"></a>**CDRC-0014** The library authenticates to each token endpoint and each PAR endpoint with `private_key_jwt`. The form contains `client_assertion_type` `urn:ietf:params:oauth:client-assertion-type:jwt-bearer` and a new client assertion. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt])
- <a id="cdrc-0015"></a>**CDRC-0015** The assertion's `iss` and `sub` are the client ID: the software product ID at the Register, and the registration's client ID at a data holder. ([CDS: Data Recipients calling the CDR Register][cds-dr-calling-register]; [CDS: Data Recipients calling Data Holders][cds-dr-calling-dh])
- <a id="cdrc-0016"></a>**CDRC-0016** The assertion's `aud` is the authorisation server's issuer. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt])
- <a id="cdrc-0017"></a>**CDRC-0017** The assertion contains a `jti` that is a new random UUID, an `iat`, and an `exp` 60 seconds after the `iat`. The library uses each assertion once only. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt]; [Judgement: JWTs that expire after 60 seconds](#cdrc-0052))

## OpenID Provider configuration

- <a id="cdrc-0020"></a>**CDRC-0020** The library fetches an authorisation server's OpenID Provider configuration from `<issuer>/.well-known/openid-configuration`. ([OpenID Connect Discovery, section 4][oidc-discovery])
- <a id="cdrc-0021"></a>**CDRC-0021** The library refuses a configuration whose `issuer` differs from the issuer that the service supplies. ([OpenID Connect Discovery, section 4.3][oidc-discovery-validation])
- <a id="cdrc-0022"></a>**CDRC-0022** The library takes each endpoint from the configuration, not from a path that it knows. For example, it takes the PAR endpoint from `pushed_authorization_request_endpoint`. ([CDS: OpenID Provider Configuration endpoint][cds-oidc-config])
- <a id="cdrc-0023"></a>**CDRC-0023** The library refetches an authorisation server's configuration and JWKS when they are more than 5 minutes old, and when a signature has a `kid` that its cached JWKS lacks. It refetches at most once every 10 seconds. ([CDS: Metadata Cache Management][cds-metadata-cache]; [Judgement: the configuration is cached for 5 minutes](#cdrc-0053))

## Register

- <a id="cdrc-0030"></a>**CDRC-0030** The library obtains a Register access token with the `client_credentials` grant and the scope `cdr-register:read`. ([CDS: Data Recipients calling the CDR Register][cds-dr-calling-register])
- <a id="cdrc-0031"></a>**CDRC-0031** The library uses a Register access token until 30 seconds before its `expires_in` ends, then obtains a new token. ([CDS: Token Expiry][cds-token-expiry]; [Judgement: JWTs that expire after 60 seconds](#cdrc-0052))
- <a id="cdrc-0032"></a>**CDRC-0032** The library fetches a software product's SSA with Get Software Statement Assertion, version 4, with the industry `all`. ([CDS: Get Software Statement Assertion][cds-get-ssa]; [CDS: Endpoint Version Schedule][cds-version-schedule])
- <a id="cdrc-0033"></a>**CDRC-0033** The library fetches the data holder brands with Get Data Holder Brands, version 3, with the industry `all`. It fetches each page, with page size 1000, until the response has no `next` link. ([CDS: Get Data Holder Brands][cds-get-dh-brands]; [CDS: Pagination][cds-pagination])
- <a id="cdrc-0103"></a>**CDRC-0103** For each data holder brand, the library passes the service each entry in its `authDetails`, with the `registerUType` and the `jwksEndpoint`. ([CDS: Get Data Holder Brands][cds-get-dh-brands]; [CDS: Register API schemas][cds-register-schemas])
- <a id="cdrc-0104"></a>**CDRC-0104** The library passes the service the `recipient_base_uri` of each SSA that it fetches. ([CDS: SSA Definition][cds-ssa-definition])
- <a id="cdrc-0034"></a>**CDRC-0034** The library fetches the data recipients with Get Data Recipients, version 4, without authentication. ([CDS: Get Data Recipients][cds-get-drs])

## Registration

- <a id="cdrc-0040"></a>**CDRC-0040** The library registers a software product with `POST` to the data holder's `registration_endpoint`. The body is a JWT that the library signs, with the content type `application/jwt`. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="cdrc-0041"></a>**CDRC-0041** The registration JWT contains these claims. ([CDS: Registration Request using JWT][cds-registration-request]; [Judgement: JWTs that expire after 60 seconds](#cdrc-0052))
  - `iss`: the software product ID
  - `aud`: the data holder's issuer
  - `iat`, `exp` 60 seconds after `iat`, and a new random `jti`
  - `token_endpoint_auth_method`: `private_key_jwt`
  - `token_endpoint_auth_signing_alg`, `request_object_signing_alg`, `id_token_signed_response_alg` and `authorization_signed_response_alg`: `PS256`
  - `grant_types`: `client_credentials`, `authorization_code` and `refresh_token`
  - `response_types`: `code`
  - `application_type`: `web`
  - `redirect_uris`: the redirect URIs that the service supplies
  - `software_statement`: an SSA that the library fetched from the Register for this request
- <a id="cdrc-0042"></a>**CDRC-0042** The registration JWT contains no `id_token_encrypted_response_alg`, no `id_token_encrypted_response_enc` and no claim for encrypting the authorisation response. ([CDS: Registration Request using JWT][cds-registration-request])
- <a id="cdrc-0043"></a>**CDRC-0043** The library passes the `client_id` from a successful registration response to the service and refuses a response without a `client_id`. ([CDS: Registration Response][cds-registration-response])
- <a id="cdrc-0044"></a>**CDRC-0044** When the registration fails, the library passes the response's `error` to the service. ([CDS: Registration Errors][cds-registration-errors])

## Pushed authorisation request

- <a id="cdrc-0060"></a>**CDRC-0060** The library starts an authorisation flow with `POST` to the PAR endpoint. The form contains the client assertion and a `request` parameter with the request object, and no other authorisation parameter. ([CDS: Pushed Authorisation endpoint][cds-par-endpoint]; [FAPI 1.0 Advanced, section 5.2.3][fapi-advanced-client], item 8)
- <a id="cdrc-0061"></a>**CDRC-0061** The request object contains these claims. ([CDS: Request Object, Data Recipient Software Products][cds-request-object-dr]; [FAPI 1.0 Advanced, section 5.2.3][fapi-advanced-client], items 8 and 10; [JARM, section 2.3][jarm-response-mode])
  - `iss` and `client_id`: the registration's client ID
  - `aud`: the data holder's issuer
  - `nbf` and `iat`: the request time, and `exp`: 10 minutes after `nbf`
  - `jti`: a new random UUID
  - `response_type`: `code`, and `response_mode`: `jwt`
  - `redirect_uri`, `scope` and `claims.sharing_duration`: the values that the service supplies
  - `state` and `nonce`: values of 128 bits or more from a cryptographic random source
  - `code_challenge`: the S256 challenge of a new code verifier, and `code_challenge_method`: `S256`
  - `claims.id_token.acr`: essential, with the value `urn:cds.au:cdr:2`
- <a id="cdrc-0062"></a>**CDRC-0062** The request object contains no `cdr_arrangement_id`. ([Judgement: arrangements cannot be amended](../authserver/design/authorisation-request.md#auth-0120))
- <a id="cdrc-0063"></a>**CDRC-0063** The code verifier is 43 to 128 characters from a cryptographic random source. ([RFC 7636, section 4.1][rfc7636-verifier])
- <a id="cdrc-0064"></a>**CDRC-0064** The library passes the service the authorisation endpoint URL with the response's `client_id` and `request_uri`, and no other parameter. The service stores the `state`, the `nonce` and the code verifier with the flow. ([RFC 9126, section 4][rfc9126-authorise])

## Authorisation response

- <a id="cdrc-0070"></a>**CDRC-0070** The library validates the redirect's `response` parameter as JARM specifies. When any of these checks fails, it refuses the response. ([JARM, section 4.4][jarm-validation]; [FAPI 1.0 Advanced, section 5.2.3.2][fapi-advanced-client-jarm])
  - the signature, with a key from the data holder's JWKS and the registration's `authorization_signed_response_alg`
  - the `iss` is the issuer of the data holder where the flow started
  - the `aud` is the registration's client ID
  - the `exp` is after the time of the check
- <a id="cdrc-0071"></a>**CDRC-0071** The library refuses a response whose `state` differs from the flow's `state`. ([JARM, section 4.4][jarm-validation]; [RFC 9700, section 4.7.1][rfc9700-csrf])
- <a id="cdrc-0072"></a>**CDRC-0072** When a valid response contains `error`, the library passes the `error` and the `error_description` to the service. ([JARM, section 2.1][jarm-response])
- <a id="cdrc-0073"></a>**CDRC-0073** The library refuses an unsigned response and a response with the algorithm `none`. ([JARM, section 4.4][jarm-validation])

## Tokens

- <a id="cdrc-0080"></a>**CDRC-0080** The library exchanges a code with the `authorization_code` grant, the flow's `redirect_uri` and the flow's code verifier. It uses each code once only. ([CDS: Authentication Flows][cds-authentication-flows]; [RFC 7636, section 4.5][rfc7636-token])
- <a id="cdrc-0081"></a>**CDRC-0081** The library refuses a response to the `authorization_code` grant that lacks `access_token`, `id_token` or `expires_in`. For a sharing duration of more than 0, it also refuses a response that lacks `refresh_token`. ([CDS: Tokens][cds-tokens]; [CDS: Requesting Sharing Duration][cds-sharing-duration])
- <a id="cdrc-0082"></a>**CDRC-0082** The library passes the token response's `cdr_arrangement_id` to the service. ([CDS: CDR Arrangement ID][cds-arrangement-id])
- <a id="cdrc-0083"></a>**CDRC-0083** The library validates the ID token of a response to the `authorization_code` grant. When any of these checks fails, it refuses the token response. ([OpenID Connect Core, section 3.1.3.7][oidc-id-token-validation]; [CDS: ID Token][cds-id-token])
  - the signature, with a key from the data holder's JWKS and the registration's `id_token_signed_response_alg`
  - the `iss` is the data holder's issuer
  - the `aud` is the client ID, or a list that contains the client ID
  - the `exp` is after the time of the check
  - the `nonce` is the flow's `nonce`
  - the `acr` is `urn:cds.au:cdr:2` or `urn:cds.au:cdr:3`
- <a id="cdrc-0084"></a>**CDRC-0084** The library refuses an encrypted ID token. ([CDS: ID Token][cds-id-token])
- <a id="cdrc-0085"></a>**CDRC-0085** The library refreshes an access token with the `refresh_token` grant. When the response contains a new refresh token, the library passes it to the service. ([CDS: Refresh Token][cds-refresh-token])
- <a id="cdrc-0087"></a>**CDRC-0087** When a response to the `refresh_token` grant contains an ID token, the library validates it with [the ID token checks](#cdrc-0083), except the `nonce`. A response without an ID token is valid. ([OpenID Connect Core, section 12.2][oidc-refresh-response])
- <a id="cdrc-0086"></a>**CDRC-0086** When the token endpoint returns `invalid_grant`, the library reports to the service an error that says the grant ended. ([RFC 6749, section 5.2][rfc6749-token-errors])

## Arrangement revocation

- <a id="cdrc-0088"></a>**CDRC-0088** The library revokes an arrangement with `POST` to the data holder's `cdr_arrangement_revocation_endpoint`, with the client assertion and the `cdr_arrangement_id` in the form. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation])
- <a id="cdrc-0089"></a>**CDRC-0089** The library reports a 204 response to the service as success and a 422 response as an invalid arrangement. It reports every other response as an error. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation])

## Resource calls

- <a id="cdrc-0090"></a>**CDRC-0090** Each call to a resource API carries the access token as a bearer token, the `x-v` that the service supplies and no `x-min-v`. ([CDS: HTTP Headers][cds-http-headers]; [Judgement: one version for each endpoint](#cdrc-0054))
- <a id="cdrc-0092"></a>**CDRC-0092** Each call to a resource API carries `x-fapi-auth-date` with the time that the service supplies, in RFC 7231 format in UTC. For example, `Thu, 16 Jan 2020 16:50:15 GMT`. ([CDS: HTTP Headers][cds-http-headers])
- <a id="cdrc-0093"></a>**CDRC-0093** A call that the service marks as customer present carries `x-fapi-customer-ip-address` and `x-cds-client-headers` with the values that the service supplies. Every other call carries neither header. The `x-cds-client-headers` contains only the `User-Agent`, `Accept` and `Accept-Language` headers that the service supplies, encoded in Base64. It never contains a `Cookie`, an `Authorization` or a cross-site request forgery header. ([CDS: HTTP Headers][cds-http-headers]; [CDS: NFRs, Definitions][cds-definitions])
- <a id="cdrc-0094"></a>**CDRC-0094** The library fetches each page of a paginated resource API, with the page size that the service supplies, until the response has no `next` link. It follows the `next` link only when the link is on the first request's base URI. ([CDS: Pagination][cds-pagination]; [Judgement: no redirect from a CDR endpoint](#cdrc-0050))
- <a id="cdrc-0095"></a>**CDRC-0095** When the response's `x-v` differs from the request's, the library refuses the response. ([CDS: HTTP Headers][cds-http-headers]; [Judgement: one version for each endpoint](#cdrc-0054))
- <a id="cdrc-0096"></a>**CDRC-0096** When a resource API returns an error response, the library passes the status and each error's `code` to the service. For example, a 403 with `urn:au-cds:error:cds-all:Authorisation/RevokedConsent`. ([CDS: Error Codes][cds-error-codes])

## Telemetry

- <a id="cdrc-0100"></a>**CDRC-0100** Telemetry: each call has an HTTP client span with the method, host, port, the path's route pattern and the status. For example, a call to `/cds-au/v1/banking/accounts/1234/transactions` has the route pattern `/cds-au/v1/banking/accounts/{accountId}/transactions`. ([OpenTelemetry: HTTP client spans][otel-http-client]; [no CDR data in telemetry](../platform/telemetry/DESIGN.md#tele-0004))
- <a id="cdrc-0101"></a>**CDRC-0101** Telemetry: each call's span has the attribute `http.request.header.x-fapi-interaction-id`, and the span of a call with an `x-v` has the attribute `http.request.header.x-v`, with the request's values. ([OpenTelemetry: HTTP request headers][otel-http-headers]; [Judgement: a new interaction ID for each call](#cdrc-0055))
- <a id="cdrc-0102"></a>**CDRC-0102** Telemetry: no span, metric or log from the library contains any of these values. ([no CDR data in telemetry](../platform/telemetry/DESIGN.md#tele-0004); [OWASP: Logging Cheat Sheet, data to exclude][owasp-logging-exclude])
  - a query string, a request body or a response body
  - a token, a code, a client assertion, a request object, an SSA, a code verifier, a `state` or a `nonce`
  - the `request_uri`, the `cdr_arrangement_id`, the `sub` or an account ID
  - the `x-fapi-customer-ip-address` or the `x-cds-client-headers`

## Judgements

### <a id="cdrc-0050"></a>CDRC-0050 No redirect from a CDR endpoint

- Kind: choice
- Basis: Step 3.2. A client that follows a redirect sends the next request to a host that the configuration did not name ([RFC 9700, section 4.11][rfc9700-open-redirect]). The CDS defines no redirect for these endpoints.
- Reason: A redirect or a `next` link to a different host can take an access token or a client assertion to that host. The refusal costs nothing, because no CDS endpoint redirects a software product.

### <a id="cdrc-0051"></a>CDRC-0051 Limits of 30 seconds and 10 MiB for each call

- Kind: choice
- Basis: Step 3.3. The CDS sets response times for data holders, and the slowest is a few seconds ([CDS: Performance Requirements][cds-performance]). It sets no limit for the client.
- Reason: 30 seconds is much longer than any CDS response time, so a slow data holder still answers. The time limit and the body size limit stop an unresponsive data holder from holding a worker. 10 MiB is more than a page of 1000 transactions.

### <a id="cdrc-0052"></a>CDRC-0052 JWTs that expire after 60 seconds

- Kind: choice
- Basis: Step 3.2. The CDS requires an `exp` and sets no lifetime for a client assertion or a registration JWT ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt]). The lab's data holder accepts an `exp` up to 10 minutes after the request ([the `exp` of a registration JWT](../../services/dataholder/design/registration.md#dh-0607)).
- Reason: The library sends each JWT at once, so a short life is enough and limits replay. 60 seconds, with a 30-second margin on a token, covers the difference between two clocks.

### <a id="cdrc-0053"></a>CDRC-0053 The configuration is cached for 5 minutes

- Kind: choice
- Basis: Step 3.3. The CDS sets no cache period for a data holder's configuration and JWKS ([CDS: Metadata Cache Management][cds-metadata-cache]).
- Reason: A copy for 5 minutes saves 2 calls in each flow. A new `kid` triggers an immediate JWKS refetch, so a key change does not stop a flow.

### <a id="cdrc-0054"></a>CDRC-0054 One version for each endpoint

- Kind: choice
- Basis: Step 3.3. `x-min-v` is optional ([CDS: HTTP Headers][cds-http-headers]). The Endpoint Version Schedule specifies each endpoint's version for the target CDS version ([CDS: Endpoint Version Schedule][cds-version-schedule]).
- Reason: The service parses one version of each response schema. A data holder that does not support that version returns 406, and the service shows the error, so an engineer sees the version difference.

### <a id="cdrc-0055"></a>CDRC-0055 A new interaction ID for each call

- Kind: choice
- Basis: Step 3.3. The `x-fapi-interaction-id` is optional on a request, and the data holder echoes it back ([CDS: HTTP Headers][cds-http-headers]).
- Reason: An ID from the client appears in the client's span and in the data holder's or the Register's telemetry, so an engineer can find one call on both sides. The ID is on every call, even a call that is not to a resource API, so each client span has one. A random UUID is not CDR data or personal information.

## Withdrawn

None.

[adr-0032]: ../../docs/adr/0032-issue-each-cdr-certificate-of-a-deployment-through-the-register-and-renew-it-with-no-manual-step.md
[cds-arrangement-revocation]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-arrangement-revocation-endpoint
[cds-arrangement-id]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-arrangement-id
[cds-authentication-flows]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#authentication-flows
[cds-cert-trust-model]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#certificate-trust-model
[cds-ciphers]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#ciphers
[cds-definitions]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#definitions
[cds-dr-calling-dh]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-recipients-calling-data-holders
[cds-dr-calling-register]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-recipients-calling-the-cdr-register
[cds-error-codes]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-codes
[cds-get-dh-brands]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api_get-data-holder-brands
[cds-get-drs]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api_get-data-recipients
[cds-get-ssa]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api_get-software-statement-assertion-ssa
[cds-http-headers]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#http-headers
[cds-id-token]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#id-token
[cds-jwks-endpoint]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#json-web-key-set-endpoint
[cds-metadata-cache]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#metadata-cache-management
[cds-oidc-config]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#openid-provider-configuration-endpoint
[cds-pagination]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#pagination
[cds-par-endpoint]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#pushed-authorisation-endpoint
[cds-participant-endpoints]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#participant-endpoints
[cds-performance]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#performance-requirements
[cds-private-key-jwt]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#private-key-jwt-client-authentication
[cds-refresh-token]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#refresh-token
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[cds-registration-errors]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#registration-errors
[cds-registration-request]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#registration-request-using-jwt
[cds-registration-response]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#registration-response
[cds-request-object-dr]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#security-profile_request-object_data-recipient-software-products
[cds-schema-jwk]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api_schemas_tocSjwk
[cds-sharing-duration]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#requesting-sharing-duration
[cds-ssa-definition]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#ssa-definition
[cds-token-expiry]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#token-expiry
[cds-tokens]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#tokens
[cds-use-of-mtls]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#use-of-mtls
[cds-version-schedule]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#endpoint-version-schedule
[fapi-advanced-client]: https://openid.net/specs/openid-financial-api-part-2-1_0.html#confidential-client
[fapi-advanced-client-jarm]: https://openid.net/specs/openid-financial-api-part-2-1_0.html#jarm-response-mode
[fapi-algorithms]: https://openid.net/specs/openid-financial-api-part-2-1_0.html#algorithm-considerations
[jarm-response]: https://openid.net/specs/oauth-v2-jarm.html#name-the-jwt-response-document
[jarm-response-mode]: https://openid.net/specs/oauth-v2-jarm.html#name-response-mode-jwt
[jarm-validation]: https://openid.net/specs/oauth-v2-jarm.html#name-processing-rules
[oidc-discovery]: https://openid.net/specs/openid-connect-discovery-1_0.html#ProviderConfig
[oidc-discovery-validation]: https://openid.net/specs/openid-connect-discovery-1_0.html#ProviderConfigurationValidation
[oidc-refresh-response]: https://openid.net/specs/openid-connect-core-1_0.html#RefreshTokenResponse
[oidc-id-token-validation]: https://openid.net/specs/openid-connect-core-1_0.html#IDTokenValidation
[otel-http-client]: https://opentelemetry.io/docs/specs/semconv/http/http-spans/#http-client-span
[otel-http-headers]: https://opentelemetry.io/docs/specs/semconv/registry/attributes/http/
[owasp-logging-exclude]: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html#data-to-exclude
[rfc6749-token-errors]: https://www.rfc-editor.org/rfc/rfc6749#section-5.2
[rfc7636-token]: https://www.rfc-editor.org/rfc/rfc7636#section-4.5
[rfc7636-verifier]: https://www.rfc-editor.org/rfc/rfc7636#section-4.1
[rfc9126-authorise]: https://www.rfc-editor.org/rfc/rfc9126#section-4
[rfc9700-csrf]: https://www.rfc-editor.org/rfc/rfc9700#section-4.7.1
[rfc9700-open-redirect]: https://www.rfc-editor.org/rfc/rfc9700#section-4.11
