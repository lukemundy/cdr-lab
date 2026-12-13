# Mock data recipient: Arrangement revocation

This area covers the data recipient's CDR Arrangement Revocation endpoint: the request, the bank's authentication, the arrangement checks and the response. A bank sends a notice to the endpoint when an arrangement ends at the bank, for example when the consumer withdraws the authorisation on the online bank site ([the data holder's notices](../../dataholder/design/end-of-an-arrangement.md#dh-0924)). [The consent area](consent.md#dr-1243) describes what a notice does to the consent.

## Endpoint

- <a id="dr-1212"></a>**DR-1212** The public listener serves the CDR Arrangement Revocation endpoint with `POST` at the path `/arrangements/revoke` under the recipient base URI, for example `https://sorrel:8081/arrangements/revoke`. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [the recipient base URI on the public listener](participation.md#dr-0703))
- <a id="dr-1213"></a>**DR-1213** The endpoint needs no `x-v` header. It ignores the `x-v` and `x-min-v` headers, and its response has no `x-v` header. ([CDS: Endpoint Version Schedule][cds-version-schedule]; [Judgement: no version header on the endpoint](#dr-1236))
- <a id="dr-1214"></a>**DR-1214** A request with any other method gets 405 with `Allow: POST` and the error code `urn:au-cds:error:cds-all:GeneralError/Expected`. ([CDS: HTTP Response Codes][cds-http-response-codes]; [the CDS library's 405](../../../pkg/cds/DESIGN.md#cdsl-0080))
- <a id="dr-1215"></a>**DR-1215** A request whose body is not `application/x-www-form-urlencoded` gets 415. ([CDS: HTTP Response Codes][cds-http-response-codes]; [CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation])
- <a id="dr-1216"></a>**DR-1216** Each 400, 405, 415 and 422 response uses [the CDS error format](../../../pkg/cds/DESIGN.md#cdsl-0012). A response of 401 has no body. ([CDS: Payload Conventions][cds-payload-conventions]; [RFC 6750, section 3.1][rfc6750-errors])
- <a id="dr-1217"></a>**DR-1217** The endpoint URL is the `recipient_base_uri` from [a software product SSA](../../../pkg/cdrclient/DESIGN.md#cdrc-0104) plus the path `/arrangements/revoke`. The data recipient fetches a new SSA at start-up and at each interval of [the list of banks](participation.md#dr-0716). ([CDS: SSA Definition][cds-ssa-definition]; [Judgement: the URL of the endpoint from the SSA](#dr-1237))

## Authentication of the bank

The bank authenticates with a self-signed JWT as a bearer token. The checks run in the order listed.

- <a id="dr-1218"></a>**DR-1218** A request with no `Authorization` header that uses the `Bearer` scheme gets 401 with `WWW-Authenticate: Bearer`. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [RFC 6750, section 3.1][rfc6750-errors])
- <a id="dr-1219"></a>**DR-1219** When the bearer JWT breaks any of the rules below, the request gets 401 with `WWW-Authenticate: Bearer error="invalid_token"`. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [RFC 6750, section 3.1][rfc6750-errors])
- <a id="dr-1220"></a>**DR-1220** The bearer JWT's `iss` and `sub` are equal. They are the data holder brand ID of a brand in the latest copy of the Register, in any status. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [Judgement: a notice from each data holder brand in the copy of the Register](#dr-1238))
- <a id="dr-1221"></a>**DR-1221** The bearer JWT's signature is PS256 or ES256, made with a key from the brand's `jwksEndpoint`. The `jwksEndpoint` is in [the brand's `authDetails`](../../../pkg/cdrclient/DESIGN.md#cdrc-0103) with the `registerUType` `SIGNED-JWT`. A JWT with the algorithm `none` or `RS256`, for example, gets 401. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [CDS: Register API schemas][cds-register-schemas]; [FAPI 1.0 Advanced, section 8.6][fapi-algorithms])
- <a id="dr-1222"></a>**DR-1222** The bearer JWT's `aud` is [the endpoint URL](#dr-1217), or a list that contains it. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt])
- <a id="dr-1223"></a>**DR-1223** The bearer JWT has an `exp`. The data recipient accepts an `exp` up to 30 seconds before the request time, and an `iat` or `nbf` up to 30 seconds after it. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [the authorisation server library's clock leeway](../../../pkg/authserver/design/client-authentication.md#auth-0251))
- <a id="dr-1224"></a>**DR-1224** The bearer JWT has a `jti` that the data recipient has not accepted before from the same brand. The data recipient stores each accepted `jti` until 30 seconds after its JWT's `exp`, even across a restart. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [Judgement: each jti until 30 seconds after its exp](#dr-1239))
- <a id="dr-1225"></a>**DR-1225** The data recipient fetches a bank's JWKS again when its copy is more than 5 minutes old, and when a JWT has a `kid` that the copy lacks. It fetches a bank's JWKS at most once every 10 seconds. ([CDS: Metadata Cache Management][cds-metadata-cache]; [the copy of a data holder's JWKS](../../../pkg/cdrclient/DESIGN.md#cdrc-0023))
- <a id="dr-1226"></a>**DR-1226** A request for a bank's JWKS trusts only the deployment's public CAs, follows no redirect, and stops after 5 seconds. ([the library's TLS call](../../../pkg/cdrclient/DESIGN.md#cdrc-0002); [no redirect from a CDR endpoint](../../../pkg/cdrclient/DESIGN.md#cdrc-0005); [the time limit for a JWKS request](../../../pkg/authserver/design/client-authentication.md#auth-0243))

## Arrangement JWT

- <a id="dr-1227"></a>**DR-1227** When the form has no `cdr_arrangement_jwt`, the request gets 400 with `urn:au-cds:error:cds-all:Field/Missing`, and the `detail` is `cdr_arrangement_jwt`. A form with only `cdr_arrangement_id`, for example, gets 400. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDS: Missing Required Field][cds-error-400-field-missing])
- <a id="dr-1228"></a>**DR-1228** When the `cdr_arrangement_jwt` breaks any of these rules, the request gets 400 with `urn:au-cds:error:cds-all:Field/Invalid`, and the `detail` is `cdr_arrangement_jwt`. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDS: Invalid Field][cds-error-400-field-invalid])
  - The JWT follows the bearer JWT rules for `iss`, `sub`, the signature, `aud`, the times and `jti`.
  - Its `iss` equals the bearer JWT's `iss`.
  - Its `jti` differs from the bearer JWT's `jti`.
  - It has a `cdr_arrangement_id` that is a non-empty string.
- <a id="dr-1229"></a>**DR-1229** The data recipient accepts a form that includes `cdr_arrangement_id`. When that value differs from the JWT's `cdr_arrangement_id`, the request gets 400 with `urn:au-cds:error:cds-all:Field/Invalid`, and the `detail` is `cdr_arrangement_id`. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [Judgement: 400 for two different arrangement IDs](#dr-1240))

## Arrangement

- <a id="dr-1230"></a>**DR-1230** The data recipient finds a notice's consent by its `cdr_arrangement_id`, even after it deletes the consent's tokens. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDR Rules][cdr-rules], rule 9.3(2)(a))
- <a id="dr-1231"></a>**DR-1231** The request gets 422 with `urn:au-cds:error:cds-all:Authorisation/InvalidArrangement` in each of these cases, and the `detail` is the JWT's `cdr_arrangement_id`. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDS: Invalid Consent Arrangement][cds-error-422-invalid-arrangement]; [Judgement: one 422 for each arrangement that the bank cannot end](#dr-1241))
  - No consent of the data recipient has the `cdr_arrangement_id`.
  - The consent belongs to a different bank: its data holder brand ID is not the `iss`.
  - The consent's collection consent is not current.
- <a id="dr-1232"></a>**DR-1232** When the request passes every check, the data recipient [records the notice](consent.md#dr-1243), and then responds with 204 and no body. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDR Rules][cdr-rules], rule 4.14(3))
- <a id="dr-1233"></a>**DR-1233** When two notices for one arrangement arrive at the same time, one gets 204 and the other gets 422, and the consent's stream records one notice. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDR Rules][cdr-rules], rule 9.3(2)(c))
- <a id="dr-1234"></a>**DR-1234** Performance: the endpoint responds within 10 seconds, even when it fetches the bank's JWKS. The request calls no bank except for the JWKS, and it deletes no data. ([the data holder's notice time limit](../../dataholder/design/end-of-an-arrangement.md#dh-0934); [Judgement: a record of the notice in the request, and the deletion later](#dr-1242))

## Telemetry

- <a id="dr-1235"></a>**DR-1235** Telemetry: each request's span to the endpoint has the route, the status and one of the outcomes `accepted`, `unauthenticated`, `invalid_request` and `invalid_arrangement`. When the bearer JWT is valid, the span also has the bank's data holder brand ID. The span has no JWT, no `jti` and no `cdr_arrangement_id`. ([no CDR data and no arrangement ID in telemetry](non-functional-requirements.md#dr-0018); [no secret value in telemetry](non-functional-requirements.md#dr-0001))

## Judgements

### <a id="dr-1236"></a>DR-1236 No version header on the endpoint

- Kind: choice
- Basis: Step 3.2. The Endpoint Version Schedule assigns a data recipient endpoint a standards version and no endpoint version ([CDS: Endpoint Version Schedule][cds-version-schedule]). The data holder's notice has no `x-v` ([the notice request](../../dataholder/design/end-of-an-arrangement.md#dh-0925)).
- Reason: The security profile endpoints have no version header, and a bank sends its notice without `x-v`, so refusing requests without `x-v` would refuse every notice from a bank.

### <a id="dr-1237"></a>DR-1237 The URL of the endpoint from the SSA

- Kind: choice
- Basis: Step 3.3. The JWT's `aud` is the endpoint's resource path ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]). The Register supplies the recipient base URI in the SSA ([CDS: SSA Definition][cds-ssa-definition]), and the bank sends the notice to that URI ([the notice URI](../../dataholder/design/end-of-an-arrangement.md#dh-0925)).
- Reason: The Register is then the only source of the URL, as it is for [the accreditation number](participation.md#dr-0752). A setting would be a second copy that a lab user must keep in step. The request's `Host` is not a source, because the public listener has no `Host` allowlist.

### <a id="dr-1238"></a>DR-1238 A notice from each data holder brand in the copy of the Register

- Kind: choice
- Basis: Step 3.3. The CDS has no rule on the status of a data holder brand that sends a notice ([CDS: Participant Statuses][cds-participant-statuses]). A collection consent expires when the data recipient receives the notice ([CDR Rules][cdr-rules], rule 4.14(3)).
- Reason: A bank that becomes inactive can still end its arrangements, and refusing its notice would keep a consent current that the bank ended. The JWKS on the Register still proves that the notice comes from the bank. The brand's industry does not change the checks either.

### <a id="dr-1239"></a>DR-1239 Each jti until 30 seconds after its exp

- Kind: choice
- Basis: Step 3.2. The data recipient refuses a reused self-signed JWT ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]). The CDS sets no maximum JWT lifetime. The authorisation server library stores each `jti` for longer than the JWT can be valid, plus the leeway ([the library's jti store](../../../pkg/authserver/design/client-authentication.md#auth-0250)).
- Reason: A JWT is not valid after its `exp` plus the leeway, so a reuse after that time gets 401 for its `exp`. The store then needs no fixed retention time and no maximum lifetime. The store survives a restart, so a restart does not permit a replay.

### <a id="dr-1240"></a>DR-1240 400 for two different arrangement IDs

- Kind: choice
- Basis: Step 3.2. The data recipient validates that the form value is identical to the value in the JWT ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]). The CDS specifies 400 for an invalid parameter and 422 for an invalid arrangement ([CDS: HTTP Response Codes][cds-http-response-codes]).
- Reason: Two different values make the request invalid before the data recipient looks up an arrangement. A 422 tells the bank that the arrangement ended, and the bank then completes the notice ([the completed notice](../../dataholder/design/end-of-an-arrangement.md#dh-0933)).

### <a id="dr-1241"></a>DR-1241 One 422 for each arrangement that the bank cannot end

- Kind: choice
- Basis: Step 1. The data recipient refuses a `cdr_arrangement_id` that is unrelated to the client, and responds with 422 for an arrangement identifier that is invalid or not found ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]).
- Reason: The same response for every case tells a bank nothing about another bank's arrangements. A second notice for an ended arrangement then gets 422, and the bank completes it.

### <a id="dr-1242"></a>DR-1242 A record of the notice in the request, and the deletion later

- Kind: choice
- Basis: Step 3.3. The bank abandons a notice attempt after 10 seconds and tries again ([the notice attempts](../../dataholder/design/end-of-an-arrangement.md#dh-0934)). The collection consent expires when the data recipient receives the notice ([CDR Rules][cdr-rules], rule 4.14(3)).
- Reason: The record is the only change that must happen before the response. Deleting the tokens can take longer, so a job does it after the response.

[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-arrangement-revocation]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-arrangement-revocation-endpoint
[cds-error-400-field-invalid]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-400-field-invalid
[cds-error-400-field-missing]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-400-field-missing
[cds-error-422-invalid-arrangement]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-422-authorisation-invalid-arrangement
[cds-http-response-codes]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#http-response-codes
[cds-metadata-cache]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#metadata-cache-management
[cds-participant-statuses]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#participant-statuses
[cds-payload-conventions]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#payload-conventions
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[cds-self-signed-jwt]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#self-signed-jwt-client-authentication
[cds-ssa-definition]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#ssa-definition
[cds-version-schedule]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#endpoint-version-schedule
[fapi-algorithms]: https://openid.net/specs/openid-financial-api-part-2-1_0.html#algorithm-considerations
[rfc6750-errors]: https://www.rfc-editor.org/rfc/rfc6750#section-3.1
