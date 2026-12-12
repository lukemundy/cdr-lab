# Authorisation server library: Client authentication

This area covers client authentication at each endpoint that authenticates a client: each authorisation server's token endpoint, and the data holder authorisation server's PAR, introspection, token revocation and CDR arrangement revocation endpoints.

## Client assertion

- <a id="auth-0020"></a>**AUTH-0020** A client authenticates with `private_key_jwt`: the request carries `client_assertion_type=urn:ietf:params:oauth:client-assertion-type:jwt-bearer` and a `client_assertion`. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt]; [CDS: Data Recipients calling the CDR Register][cds-dr-calling-register])
- <a id="auth-0021"></a>**AUTH-0021** The authorisation server supports no other client authentication method. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt])
- <a id="auth-0022"></a>**AUTH-0022** The assertion's `iss` and `sub` are the client ID. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt])
- <a id="auth-0023"></a>**AUTH-0023** The `client_id` parameter is optional. When present, it equals the assertion's `iss`. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt])
- <a id="auth-0024"></a>**AUTH-0024** A service must supply each client's client ID and JWKS URI. ([CDS: Client Authentication][cds-client-auth])
- <a id="auth-0025"></a>**AUTH-0025** The authorisation server validates the assertion signature with the keys at the client's JWKS URI. ([CDS: Client Authentication][cds-client-auth]; [CDS: Private Key JWT Client Authentication][cds-private-key-jwt])
- <a id="auth-0026"></a>**AUTH-0026** The authorisation server accepts an assertion that is signed with PS256 or ES256. ([FAPI 1.0 Advanced, section 8.6][fapi-algorithms]; [Judgement: the server signs with PS256 and accepts PS256 or ES256](configuration.md#auth-0013))
- <a id="auth-0240"></a>**AUTH-0240** When a service supplies a client's registered `token_endpoint_auth_signing_alg`, the authorisation server refuses an assertion from that client that uses a different algorithm. For example, a client that registered PS256 cannot authenticate with ES256. ([OpenID Connect Dynamic Client Registration 1.0, section 2][oidc-dcr-metadata])
- <a id="auth-0027"></a>**AUTH-0027** The authorisation server accepts one of these values as the assertion's `aud`. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt])
  - the issuer
  - the token endpoint URL
  - the URL of the endpoint that the client calls
- <a id="auth-0028"></a>**AUTH-0028** The authorisation server refuses an assertion with no `jti` or no `exp`. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt])
- <a id="auth-0029"></a>**AUTH-0029** The authorisation server refuses an assertion that is expired, after the [clock leeway](#auth-0251). ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt])
- <a id="auth-0030"></a>**AUTH-0030** The authorisation server refuses an assertion whose `jti` it accepted before. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt])
- <a id="auth-0250"></a>**AUTH-0250** A service must retain each `jti` that the authorisation server accepted for longer than the JWT can be valid, plus the [clock leeway](#auth-0251). That is more than 10 minutes and 30 seconds for a client assertion, and more than 60 minutes and 30 seconds for a [request object](authorisation-request.md#auth-0253). For example, the Register retains each `jti` for 1 hour and the data holder for 2 hours. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt]; [Judgement: a maximum client assertion lifetime of 10 minutes](#auth-0033); [Judgement: a clock leeway of 30 seconds](#auth-0252))
- <a id="auth-0031"></a>**AUTH-0031** The authorisation server refuses an assertion whose `exp` is more than 10 minutes after the request time. ([Judgement: a maximum client assertion lifetime of 10 minutes](#auth-0033))

## Clock leeway

- <a id="auth-0251"></a>**AUTH-0251** The authorisation server accepts a clock difference of 30 seconds or less in the time claims of a client assertion and a request object. It accepts an `iat` or `nbf` up to 30 seconds after the request time, and an `exp` up to 30 seconds before it. For example, it accepts an assertion with an `iat` 20 seconds in the future, and it refuses one with an `iat` 60 seconds in the future. ([RFC 7519, section 4.1.4][rfc7519-exp]; [Judgement: a clock leeway of 30 seconds](#auth-0252))

## Store of the JWT IDs

The library provides a JWT ID store in a PostgreSQL table that the service owns. A service that is not an authorisation server can use it too, for example [the data recipient](../../../services/datarecipient/design/arrangement-revocation.md#dr-1224).

- <a id="auth-0255"></a>**AUTH-0255** The store accepts each JWT ID once. It refuses a JWT ID that it retains, even after the service restarts. ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt]; [Judgement: one store of the JWT IDs for each service](#auth-0257))
- <a id="auth-0256"></a>**AUTH-0256** The store retains each JWT ID for a retention period that the service supplies, or until an expiry time that the service supplies for each JWT ID. After that time, it accepts the JWT ID again. ([the retention of a JWT ID](#auth-0250); [Judgement: one store of the JWT IDs for each service](#auth-0257))

## JWKS of a client

- <a id="auth-0242"></a>**AUTH-0242** When the authorisation server fetches a client's JWKS, it does not follow a redirect. For example, a JWKS URI that responds with 302 yields no keys. ([Judgement: limits on the request for the JWKS of a client](#auth-0244))
- <a id="auth-0243"></a>**AUTH-0243** Performance: the authorisation server abandons a request for a client's JWKS after 5 seconds. ([Judgement: limits on the request for the JWKS of a client](#auth-0244))

## Refusal

- <a id="auth-0032"></a>**AUTH-0032** When client authentication fails, the response is 401 with `invalid_client`, even when the client does not exist. ([RFC 6749, section 5.2][rfc6749-errors]; [Judgement: 401 for invalid_client, not the 400 of the ACCC guidance](#auth-0241))
- <a id="auth-0248"></a>**AUTH-0248** Telemetry: the log entry for a refused request contains only the error code and the error description. For example, it contains no client ID and no assertion claim. ([no CDR data or personal information in telemetry](../../platform/telemetry/DESIGN.md#tele-0004))

## Judgements

### <a id="auth-0033"></a>AUTH-0033 A maximum client assertion lifetime of 10 minutes

- Kind: choice
- Basis: Step 3.3. The CDS requires that an assertion is used once, and sets no lifetime ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt]).
- Reason: A short limit keeps the window for a stolen assertion small. The data holder uses the same limit for a registration request JWT.

### <a id="auth-0252"></a>AUTH-0252 A clock leeway of 30 seconds

- Kind: choice
- Basis: Step 3.2. The CDS and FAPI 1.0 Advanced allow no leeway for clock differences. RFC 7519 permits "some small leeway, usually no more than a few minutes, to account for clock skew" ([RFC 7519, section 4.1.4][rfc7519-exp]). As an industry benchmark, the FAPI 2.0 Security Profile requires a server to accept an `iat` or an `nbf` 10 seconds or less in the future, and to refuse one more than 60 seconds in the future. It also says: "Some ecosystems have found that the value of 30 seconds is needed to fully eliminate clock skew issues" ([FAPI 2.0 Security Profile, section 5.3.2.1][fapi2-clock]).
- Reason: The lab exists to test real clients, and real clocks are not exact. With no leeway, a correct client whose clock is 1 second ahead fails. 30 seconds is within the benchmark's range, and one value for `iat`, `nbf` and `exp` is the least complex. The value is small compared with an assertion's or request object's lifetime, so it barely widens the window for a stolen JWT. The OpenID FAPI 1.0 Advanced test plan's negative time tests are 5 minutes or more from the server's time, so the leeway does not change their results.

### <a id="auth-0241"></a>AUTH-0241 401 for invalid_client, not the 400 of the ACCC guidance

- Kind: conflict
- Basis: Step 2. ACCC guidance says: "When client authentication occurs against the token endpoint and the sub claim on the client assertion is missing or does not match the client, then the most appropriate response is to return 400: invalid_client in the body." ([CDR Support: Error scenarios and responses][support-error-scenarios]). RFC 6749 permits 401: "The authorization server MAY return an HTTP 401 (Unauthorized) status code to indicate which HTTP authentication schemes are supported" ([RFC 6749, section 5.2][rfc6749-errors]).
- Reason: The ACCC text says "most appropriate", so it is not a requirement. The authorisation server library returns 401 for every `invalid_client`, because one status code for all client authentication failures is the least complex. A client that follows RFC 6749 accepts both status codes.

### <a id="auth-0257"></a>AUTH-0257 One store of the JWT IDs for each service

- Kind: choice
- Basis: Step 3.3. The Register, the data holder and the data recipient each refuse a JWT ID that they accepted earlier ([CDS: Private Key JWT Client Authentication][cds-private-key-jwt]; [CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]). Each service has its own database ([ADR 0002][adr-0002]).
- Reason: One implementation of the rule replaces a copy in each service. The service supplies the table, so the store lives in the service's own database. An expiry time for each JWT ID lets a service retain a JWT ID until its JWT expires, with no fixed retention period.

### <a id="auth-0244"></a>AUTH-0244 Limits on the request for the JWKS of a client

- Kind: choice
- Basis: Step 3.2. A server that fetches a URL that a client supplied must not follow a redirect ([OWASP: Server-Side Request Forgery Prevention][owasp-ssrf]).
- Reason: A redirect can send the request to a host that the registration does not name. A JWKS URI that does not reply must not hold a client's request open indefinitely.

[cds-private-key-jwt]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#private-key-jwt-client-authentication
[cds-dr-calling-register]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-recipients-calling-the-cdr-register
[cds-client-auth]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#client-authentication
[cds-self-signed-jwt]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#self-signed-jwt-client-authentication
[adr-0002]: ../../../docs/adr/0002-data-store.md
[fapi-algorithms]: https://openid.net/specs/openid-financial-api-part-2-1_0.html#algorithm-considerations
[rfc6749-errors]: https://www.rfc-editor.org/rfc/rfc6749#section-5.2
[support-error-scenarios]: https://cdr-support.zendesk.com/hc/en-us/articles/5729181240591
[oidc-dcr-metadata]: https://openid.net/specs/openid-connect-registration-1_0.html#ClientMetadata
[rfc7519-exp]: https://www.rfc-editor.org/rfc/rfc7519#section-4.1.4
[fapi2-clock]: https://openid.net/specs/fapi-security-profile-2_0-final.html#section-5.3.2.1
[owasp-ssrf]: https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html
