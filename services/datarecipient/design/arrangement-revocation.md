# Mock data recipient: Arrangement revocation

This area gives the CDR Arrangement Revocation endpoint of the data recipient: the request, the authentication of the bank, the checks of the arrangement and the response. A bank sends a notice to the endpoint when an arrangement ends at the bank, for example when the consumer withdraws the authorisation on the online bank site ([the notices of the data holder](../../dataholder/design/end-of-an-arrangement.md#dh-0924)). [The consent area](consent.md#dr-1243) gives the effect of a notice on the consent.

## Endpoint

- <a id="dr-1212"></a>**DR-1212** The public listener serves the CDR Arrangement Revocation endpoint with `POST` at the path `/arrangements/revoke` of the recipient base URI. For example, `https://sorrel:8081/arrangements/revoke`. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [the recipient base URI on the public listener](participation.md#dr-0703))
- <a id="dr-1213"></a>**DR-1213** The endpoint needs no `x-v` header. It ignores the `x-v` and the `x-min-v` headers, and its response has no `x-v` header. ([CDS: Endpoint Version Schedule][cds-version-schedule]; [Judgement: no version header on the endpoint](#dr-1236))
- <a id="dr-1214"></a>**DR-1214** A request with a different method gets 405 with `Allow: POST` and the error code `urn:au-cds:error:cds-all:GeneralError/Expected`. ([CDS: HTTP Response Codes][cds-http-response-codes]; [the 405 of the CDS library](../../../pkg/cds/DESIGN.md#cdsl-0080))
- <a id="dr-1215"></a>**DR-1215** A request with a body that is not `application/x-www-form-urlencoded` gets 415. ([CDS: HTTP Response Codes][cds-http-response-codes]; [CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation])
- <a id="dr-1216"></a>**DR-1216** Each response of 400, 405, 415 and 422 has [the CDS error format](../../../pkg/cds/DESIGN.md#cdsl-0012). A response of 401 has no body. ([CDS: Payload Conventions][cds-payload-conventions]; [RFC 6750, section 3.1][rfc6750-errors])
- <a id="dr-1217"></a>**DR-1217** The URL of the endpoint is the `recipient_base_uri` of [an SSA of the software product](../../../pkg/cdrclient/DESIGN.md#cdrc-0104) and the path `/arrangements/revoke`. The data recipient gets a new SSA at start-up and at each interval of [the list of banks](participation.md#dr-0716). ([CDS: SSA Definition][cds-ssa-definition]; [Judgement: the URL of the endpoint from the SSA](#dr-1237))

## Authentication of the bank

The bank authenticates with a self-signed JWT as a bearer token. These checks occur in the sequence of the list.

- <a id="dr-1218"></a>**DR-1218** A request with no `Authorization` header with the `Bearer` scheme gets 401 with `WWW-Authenticate: Bearer`. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [RFC 6750, section 3.1][rfc6750-errors])
- <a id="dr-1219"></a>**DR-1219** When the bearer JWT does not obey one of the rules below, the request gets 401 with `WWW-Authenticate: Bearer error="invalid_token"`. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [RFC 6750, section 3.1][rfc6750-errors])
- <a id="dr-1220"></a>**DR-1220** The `iss` and the `sub` of the bearer JWT are equal. They are the data holder brand ID of a brand in the last copy of the Register, in each status. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [Judgement: a notice from each data holder brand in the copy of the Register](#dr-1238))
- <a id="dr-1221"></a>**DR-1221** The signature of the bearer JWT is PS256 or ES256, with a key of the `jwksEndpoint` of the brand. The `jwksEndpoint` is in [the `authDetails` of the brand](../../../pkg/cdrclient/DESIGN.md#cdrc-0103) with the `registerUType` `SIGNED-JWT`. For example, a JWT with the algorithm `none` or `RS256` gets 401. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [CDS: Register API schemas][cds-register-schemas]; [FAPI 1.0 Advanced, section 8.6][fapi-algorithms])
- <a id="dr-1222"></a>**DR-1222** The `aud` of the bearer JWT is [the URL of the endpoint](#dr-1217), or a list that contains it. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt])
- <a id="dr-1223"></a>**DR-1223** The bearer JWT has an `exp`. The data recipient accepts an `exp` that is 30 seconds or less before the time of the request, and an `iat` or an `nbf` that is 30 seconds or less after it. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [the clock leeway of the authorisation server library](../../../pkg/authserver/design/client-authentication.md#auth-0251))
- <a id="dr-1224"></a>**DR-1224** The bearer JWT has a `jti` that the data recipient did not accept before from the same brand. The data recipient keeps each `jti` that it accepts until 30 seconds after the `exp` of its JWT, also after a restart. ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]; [Judgement: each jti until 30 seconds after its exp](#dr-1239))
- <a id="dr-1225"></a>**DR-1225** The data recipient gets the JWKS of a bank again when its copy is more than 5 minutes old, and when a JWT has a `kid` that its copy does not have. It gets the JWKS of a bank one time each 10 seconds at most. ([CDS: Metadata Cache Management][cds-metadata-cache]; [the copy of the JWKS of a data holder](../../../pkg/cdrclient/DESIGN.md#cdrc-0023))
- <a id="dr-1226"></a>**DR-1226** A request for the JWKS of a bank trusts only the public CAs of the deployment, follows no redirect, and stops after 5 seconds. ([a TLS call of the library](../../../pkg/cdrclient/DESIGN.md#cdrc-0002); [no redirect from a CDR endpoint](../../../pkg/cdrclient/DESIGN.md#cdrc-0005); [the limit of a request for a JWKS](../../../pkg/authserver/design/client-authentication.md#auth-0243))

## Arrangement JWT

- <a id="dr-1227"></a>**DR-1227** When the form has no `cdr_arrangement_jwt`, the request gets 400 with `urn:au-cds:error:cds-all:Field/Missing`, and the `detail` is `cdr_arrangement_jwt`. For example, a form with only `cdr_arrangement_id` gets 400. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDS: Missing Required Field][cds-error-400-field-missing])
- <a id="dr-1228"></a>**DR-1228** When the `cdr_arrangement_jwt` does not obey one of these rules, the request gets 400 with `urn:au-cds:error:cds-all:Field/Invalid`, and the `detail` is `cdr_arrangement_jwt`. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDS: Invalid Field][cds-error-400-field-invalid])
  - The JWT obeys the rules of the bearer JWT for `iss`, `sub`, the signature, `aud`, the times and `jti`.
  - Its `iss` is the `iss` of the bearer JWT.
  - Its `jti` is not the `jti` of the bearer JWT.
  - It has a `cdr_arrangement_id` that is a string and not empty.
- <a id="dr-1229"></a>**DR-1229** The data recipient accepts a form that also has `cdr_arrangement_id`. When that value is not equal to the `cdr_arrangement_id` of the JWT, the request gets 400 with `urn:au-cds:error:cds-all:Field/Invalid`, and the `detail` is `cdr_arrangement_id`. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [Judgement: 400 for two different arrangement IDs](#dr-1240))

## Arrangement

- <a id="dr-1230"></a>**DR-1230** The data recipient finds the consent of a notice by its `cdr_arrangement_id`, also after it deletes the tokens of the consent. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDR Rules][cdr-rules], rule 9.3(2)(a))
- <a id="dr-1231"></a>**DR-1231** The request gets 422 with `urn:au-cds:error:cds-all:Authorisation/InvalidArrangement` in each of these cases. The `detail` is the `cdr_arrangement_id` of the JWT. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDS: Invalid Consent Arrangement][cds-error-422-invalid-arrangement]; [Judgement: one 422 for each arrangement that the bank cannot end](#dr-1241))
  - No consent of the data recipient has the `cdr_arrangement_id`.
  - The consent has a different bank. That is, the data holder brand ID of the consent is not the `iss`.
  - The collection consent of the consent is not current.
- <a id="dr-1232"></a>**DR-1232** When the request passes each check, the data recipient [records the notice](consent.md#dr-1243), and then responds with 204 and no body. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDR Rules][cdr-rules], rule 4.14(3))
- <a id="dr-1233"></a>**DR-1233** When two notices for one arrangement arrive at the same time, one gets 204 and the other gets 422. The stream of the consent records one notice. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [CDR Rules][cdr-rules], rule 9.3(2)(c))
- <a id="dr-1234"></a>**DR-1234** Performance: the endpoint responds within 10 seconds, also when it gets the JWKS of the bank. The request calls no bank other than for the JWKS, and it deletes no data. ([the time limit of a notice of the data holder](../../dataholder/design/end-of-an-arrangement.md#dh-0934); [Judgement: a record of the notice in the request, and the deletion later](#dr-1242))

## Telemetry

- <a id="dr-1235"></a>**DR-1235** Telemetry: the span of each request to the endpoint has the route, the status and one of the outcomes `accepted`, `unauthenticated`, `invalid_request` and `invalid_arrangement`. When the bearer JWT is valid, the span also has the data holder brand ID of the bank. The span has no JWT, no `jti` and no `cdr_arrangement_id`. ([no CDR data and no arrangement ID in telemetry](non-functional-requirements.md#dr-0018); [no secret value in telemetry](non-functional-requirements.md#dr-0001))

## Judgements

### <a id="dr-1236"></a>DR-1236 No version header on the endpoint

- Kind: choice
- Basis: Step 3.2. The Endpoint Version Schedule gives the endpoint of a data recipient a standards version and no endpoint version ([CDS: Endpoint Version Schedule][cds-version-schedule]). The notice of the data holder has no `x-v` ([the request of a notice](../../dataholder/design/end-of-an-arrangement.md#dh-0925)).
- Reason: The endpoints of the security profile have no version header. A refusal of a request with no `x-v` refuses each notice of a bank.

### <a id="dr-1237"></a>DR-1237 The URL of the endpoint from the SSA

- Kind: choice
- Basis: Step 3.3. The `aud` of the JWT is the resource path of the endpoint ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]). The Register gives the recipient base URI in the SSA ([CDS: SSA Definition][cds-ssa-definition]), and the bank sends the notice to that URI ([the URI of a notice](../../dataholder/design/end-of-an-arrangement.md#dh-0925)).
- Reason: The Register is then the one source of the URL, as for [the accreditation number](participation.md#dr-0752). A setting is a second copy that a lab user must keep equal. The `Host` of the request is not a source, because the public listener has no `Host` allowlist.

### <a id="dr-1238"></a>DR-1238 A notice from each data holder brand in the copy of the Register

- Kind: choice
- Basis: Step 3.3. The CDS gives no rule for the status of a data holder brand that sends a notice ([CDS: Participant Statuses][cds-participant-statuses]). A collection consent expires when the data recipient receives the notice ([CDR Rules][cdr-rules], rule 4.14(3)).
- Reason: A bank that becomes inactive can still end its arrangements, and a refusal keeps a consent current that the bank ended. The JWKS on the Register still proves that the notice is from the bank. The industry of the brand also does not change the checks.

### <a id="dr-1239"></a>DR-1239 Each jti until 30 seconds after its exp

- Kind: choice
- Basis: Step 3.2. The data recipient refuses the reuse of a self-signed JWT ([CDS: Self-signed JWT Client Authentication][cds-self-signed-jwt]). The CDS gives no maximum lifetime of the JWT. The authorisation server library keeps each `jti` for longer than the JWT can be valid, plus the leeway ([the jti store of the library](../../../pkg/authserver/design/client-authentication.md#auth-0250)).
- Reason: A JWT is not valid after its `exp` and the leeway, so a reuse after that time gets 401 for its `exp`. The store then needs no fixed time and no maximum lifetime. A restart keeps the store, so a restart does not permit a replay.

### <a id="dr-1240"></a>DR-1240 400 for two different arrangement IDs

- Kind: choice
- Basis: Step 3.2. The data recipient validates that the form value is identical to the value in the JWT ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]). The CDS gives 400 for a parameter that is not valid, and 422 for an arrangement that is not valid ([CDS: HTTP Response Codes][cds-http-response-codes]).
- Reason: Two different values make the request not valid before the data recipient finds an arrangement. A 422 tells the bank that the arrangement ended, and the bank then completes the notice ([the complete notice](../../dataholder/design/end-of-an-arrangement.md#dh-0933)).

### <a id="dr-1241"></a>DR-1241 One 422 for each arrangement that the bank cannot end

- Kind: choice
- Basis: Step 1. The data recipient refuses a `cdr_arrangement_id` that is not related to the client, and responds with 422 for an arrangement identifier that is not valid or not found ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]).
- Reason: The same response for each case tells a bank nothing about the arrangements of a different bank. A second notice for an ended arrangement then gets 422, and the bank completes it.

### <a id="dr-1242"></a>DR-1242 A record of the notice in the request, and the deletion later

- Kind: choice
- Basis: Step 3.3. The bank stops a notice after 10 seconds and tries again ([the attempts of a notice](../../dataholder/design/end-of-an-arrangement.md#dh-0934)). The collection consent expires at the receipt of the notice ([CDR Rules][cdr-rules], rule 4.14(3)).
- Reason: The record is the only change that must occur before the response. The deletion of the tokens can take more time, so a job does it after the response.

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
