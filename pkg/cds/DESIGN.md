# CDS HTTP library

The CDS HTTP library implements the Consumer Data Standards HTTP rules that the CDR APIs of every lab service share: version negotiation, the `Accept` header check, the interaction ID, the CDS error format, responses for an unknown path or method, pagination, the response envelope, CORS, the TLS and mTLS profile, server certificate reload, and a CRL-based revocation check of client certificates. Each service chooses the endpoints that each rule applies to, and its own specification records that choice.

## Context

```mermaid
flowchart LR
  service["CDR participant service<br>[External system]"]
  library["CDS HTTP library<br>[System]"]
  client["CDR client<br>[External system]"]
  crl["CRL server<br>[External system]"]

  service -- "Applies the CDS HTTP rules to its endpoints<br>Go API" --> library
  client -- "Calls the CDS APIs<br>HTTPS, mTLS" --> library
  library -- "Fetches the CRL of a client certificate<br>HTTP" --> crl

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class library system
  class service,client,crl external
```

## Library specifications

| Library | Specification |
|---|---|
| `pkg/platform/httproute` | None. |
| `pkg/platform/jsonhttp` | [JSON body library](../platform/jsonhttp/DESIGN.md) |

## Goals

- One implementation of each CDS HTTP rule that two or more services share.
- One judgement for each rule that the CDS leaves open, shared by all services.

## Non-goals

- Which endpoints each rule applies to, the supported versions and the CORS headers that a service exposes. Each service's specification covers them.
- The source of a service's server certificates. The service supplies them, and the library [uses a renewed certificate](#cdsl-0089).
- Reloading a CA bundle. A new CA needs a fresh deployment.
- The Register's revocation check. The Register checks client certificates with its own CRL ([the Register checks with its newest CRL](../../services/register/design/certificate-revocation.md#reg-0726)).
- The errors of the security endpoints and the lab-only interfaces, which have their own formats.

## Versioning

- <a id="cdsl-0001"></a>**CDSL-0001** A service must supply each versioned endpoint's lowest and highest supported version. ([CDS: HTTP Headers][cds-http-headers])
- <a id="cdsl-0002"></a>**CDSL-0002** When a request to a versioned endpoint lacks an `x-v` header, the response is 400 with `urn:au-cds:error:cds-all:Header/Missing`. ([CDS: Missing Required Header][cds-error-400-header-missing])
- <a id="cdsl-0003"></a>**CDSL-0003** When `x-v` or `x-min-v` is not a positive integer, the response is 400 with `urn:au-cds:error:cds-all:Header/InvalidVersion`. ([CDS: Invalid Version][cds-error-400-invalid-version]; [Judgement: 400 for a version value that is not valid, as the CDS says](#cdsl-0059))
- <a id="cdsl-0004"></a>**CDSL-0004** A positive integer in a version header consists only of decimal digits and has a value of 1 or more. For example, `003` is valid, and `+3` is not valid. ([CDS: Invalid Version][cds-error-400-invalid-version]; [Judgement: only decimal digits in a version header, with leading zeros](#cdsl-0060))
- <a id="cdsl-0005"></a>**CDSL-0005** A version value too large for an integer is higher than every supported version. ([Judgement: only decimal digits in a version header, with leading zeros](#cdsl-0060))
- <a id="cdsl-0006"></a>**CDSL-0006** The endpoint serves the highest supported version between `x-min-v` and `x-v`. ([CDS: HTTP Headers][cds-http-headers])
- <a id="cdsl-0007"></a>**CDSL-0007** When `x-min-v` is equal to or higher than `x-v`, the endpoint ignores `x-min-v`. ([CDS: HTTP Headers][cds-http-headers])
- <a id="cdsl-0008"></a>**CDSL-0008** When the endpoint supports no requested version, the response is 406 with `urn:au-cds:error:cds-all:Header/UnsupportedVersion`. ([CDS: Unsupported Version][cds-error-406-unsupported-version])
- <a id="cdsl-0009"></a>**CDSL-0009** After a successful version negotiation, every response from the endpoint, including an error response, has an `x-v` header with the version served. ([CDS: HTTP Headers][cds-http-headers])

## Accept header

These rules apply to each versioned endpoint.

- <a id="cdsl-0071"></a>**CDSL-0071** When a request's `Accept` header permits no JSON response in UTF-8, the response is 406 with `urn:au-cds:error:cds-all:Header/Invalid`, and the `detail` is `Accept`. For example, `Accept: application/xml`. ([CDS: Request Headers][cds-request-headers]; [CDS: HTTP Response Codes][cds-http-response-codes]; [Judgement: Header/Invalid for an Accept header that permits no JSON](#cdsl-0076))
- <a id="cdsl-0072"></a>**CDSL-0072** A media range in the `Accept` header permits a JSON response when it is `*/*`, `application/*` or `application/json`, in upper or lower case. ([CDS: Request Headers][cds-request-headers]; [RFC 9110, section 12.5.1][rfc9110-accept])
- <a id="cdsl-0073"></a>**CDSL-0073** A media range permits a response in UTF-8 when it has no `charset` parameter, or a `charset` of `utf-8` in upper or lower case. For example, `application/json;charset=iso-8859-1` permits no JSON response in UTF-8. ([CDS: HTTP Response Codes][cds-http-response-codes])
- <a id="cdsl-0074"></a>**CDSL-0074** A media range with a quality value of 0, or a non-numeric quality value, permits no response. For example, `application/json;q=0`. ([RFC 9110, section 12.4.2][rfc9110-quality])
- <a id="cdsl-0079"></a>**CDSL-0079** An absent or empty `Accept` header permits a JSON response. ([CDS: Request Headers][cds-request-headers]; [Judgement: an empty Accept header is absent](#cdsl-0077))
- <a id="cdsl-0075"></a>**CDSL-0075** The endpoint checks the `Accept` header before the version headers. For example, a request with `Accept: application/xml` and no `x-v` receives 406. ([Judgement: the Accept header before the version headers](#cdsl-0078))

## Interaction ID

- <a id="cdsl-0010"></a>**CDSL-0010** Each response carries an `x-fapi-interaction-id` header. Its value is the request's `x-fapi-interaction-id`, or a new [RFC 4122][rfc4122] UUID when the request has none. ([CDS: HTTP Headers][cds-http-headers])
- <a id="cdsl-0011"></a>**CDSL-0011** A service must apply the interaction ID to every CDS API, even an API without authentication. ([CDS: HTTP Headers][cds-http-headers]; [Judgement: the interaction ID on each CDS API](#cdsl-0061))

## Error format

- <a id="cdsl-0012"></a>**CDSL-0012** An error response uses the CDS error format: a JSON object with an `errors` list, where each error has a `code`, a `title` and a `detail`. ([CDS: Error Codes][cds-error-codes])
- <a id="cdsl-0013"></a>**CDSL-0013** An error's `title` is the title that the CDS error list lists for its code. ([CDS: Error Codes][cds-error-codes])
- <a id="cdsl-0014"></a>**CDSL-0014** An error contains no `meta` object. ([CDS: Error Codes][cds-error-codes]; [Judgement: no meta object in an error](#cdsl-0062))
- <a id="cdsl-0015"></a>**CDSL-0015** When an unexpected server error occurs, the response is 500 with `urn:au-cds:error:cds-all:GeneralError/Unexpected`. ([CDS: Unexpected Error][cds-error-5xx-unexpected])
- <a id="cdsl-0016"></a>**CDSL-0016** An unexpected error's `detail` does not reveal its cause. ([CDS: Unexpected Error][cds-error-5xx-unexpected])

## Unknown paths and methods

These rules apply to each listener of a service that uses them, and to every other endpoint of that listener.

- <a id="cdsl-0080"></a>**CDSL-0080** When the request path supports a different method, the response is 405 with `urn:au-cds:error:cds-all:GeneralError/Expected`. For example, `POST` to a path that supports only `GET`. ([CDS: HTTP Response Codes][cds-http-response-codes]; [Judgement: GeneralError/Expected for a method that the path does not support](#cdsl-0083))
- <a id="cdsl-0081"></a>**CDSL-0081** A 405 response carries an `Allow` header listing each method that the path supports. A path that supports `GET` also supports `HEAD`. For example, `Allow: GET, HEAD`. ([RFC 9110, section 15.5.6][rfc9110-405]; [RFC 9110, section 9.3.2][rfc9110-head])
- <a id="cdsl-0082"></a>**CDSL-0082** When no method of the listener supports the request path, the response is 404 with `urn:au-cds:error:cds-all:Resource/NotFound`, and the `detail` that the service supplies. ([CDS: Resource Not Found][cds-error-404-not-found])

## Pagination

- <a id="cdsl-0017"></a>**CDSL-0017** When a request to a paginated endpoint has no `page`, the response returns page 1. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0018"></a>**CDSL-0018** When a request to a paginated endpoint has no `page-size`, the page size is 25. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0019"></a>**CDSL-0019** The maximum page size is 1000. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0020"></a>**CDSL-0020** When `page` is not a positive integer, the response is 400 with `urn:au-cds:error:cds-all:Field/Invalid`, and the `detail` is `page`. ([CDS: Invalid Field][cds-error-400-field-invalid])
- <a id="cdsl-0021"></a>**CDSL-0021** When `page-size` is not a positive integer, the response is 400 with `urn:au-cds:error:cds-all:Field/Invalid`, and the `detail` is `page-size`. For example, `abc`, `0` and `-1`. ([CDS: Invalid Field][cds-error-400-field-invalid])
- <a id="cdsl-0070"></a>**CDSL-0070** When `page-size` is more than 1000, the response is 400 with `urn:au-cds:error:cds-all:Field/InvalidPageSize`, and the `detail` is `page-size`. ([CDS: Invalid Page Size][cds-error-400-invalid-page-size]; [CDS: Pagination][cds-pagination])
- <a id="cdsl-0022"></a>**CDSL-0022** A `page` or `page-size` with an empty value is treated as absent. ([Judgement: an empty page parameter is absent](#cdsl-0063))
- <a id="cdsl-0023"></a>**CDSL-0023** When the requested page is after the last page, the response is 422 with `urn:au-cds:error:cds-all:Field/InvalidPage`, and the `detail` is the number of pages. ([CDS: Invalid Page][cds-error-422-invalid-page]; [Judgement: 422 for a page out of range, as the CDS says](#cdsl-0064))
- <a id="cdsl-0024"></a>**CDSL-0024** Page 1 of an empty list is in range. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0025"></a>**CDSL-0025** A page's `links` object contains `self`, which is the link to the requested page. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0026"></a>**CDSL-0026** When the list has records, `links` contains `first` and `last`. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0027"></a>**CDSL-0027** After the first page, `links` contains `prev`. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0028"></a>**CDSL-0028** Before the last page, `links` contains `next`. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0029"></a>**CDSL-0029** Each link is the base URI that the service supplies plus the request path, with `page`, `page-size` and the filters that the service supplies. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0030"></a>**CDSL-0030** A service must supply each request filter that the endpoint supports, so that each link keeps the filters. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0031"></a>**CDSL-0031** A page's `meta` object contains `totalRecords` and `totalPages`. When the list has no records, `totalPages` is 0. ([CDS: Pagination][cds-pagination])
- <a id="cdsl-0032"></a>**CDSL-0032** A page of transactions contains `meta.isQueryParamUnsupported` with the value `false`. ([CDS: Get Transactions For Account][cds-get-transactions])
- <a id="cdsl-0033"></a>**CDSL-0033** A service must support each query parameter of an endpoint that returns a page of transactions. ([CDS: Get Transactions For Account][cds-get-transactions])

## Response envelope

- <a id="cdsl-0034"></a>**CDSL-0034** A response that is not paginated contains `data`, `links.self` and an empty `meta` object. ([CDS: Payload Conventions][cds-payload-conventions])
- <a id="cdsl-0035"></a>**CDSL-0035** A response's `links.self` is the base URI that the service supplies plus the request path. ([CDS: Payload Conventions][cds-payload-conventions])

## CORS

- <a id="cdsl-0036"></a>**CDSL-0036** A service must apply the CORS rules only to APIs without authentication. ([CDS: CORS][cds-cors])
- <a id="cdsl-0037"></a>**CDSL-0037** Each response from an endpoint with the CORS rules, including an error response, carries `Access-Control-Allow-Origin: *`. ([CDS: CORS][cds-cors])
- <a id="cdsl-0038"></a>**CDSL-0038** Each response that is not a preflight response carries `Access-Control-Expose-Headers` with the list of headers that the service supplies. ([Fetch: CORS protocol][fetch-cors])
- <a id="cdsl-0039"></a>**CDSL-0039** When a request is `OPTIONS` with an `Access-Control-Request-Method` header, the response is a preflight response: 204 with `Access-Control-Allow-Origin: *` and `Access-Control-Allow-Methods: GET`. ([Fetch: CORS protocol][fetch-cors])
- <a id="cdsl-0040"></a>**CDSL-0040** When a preflight request has `Access-Control-Request-Headers`, the response carries an `Access-Control-Allow-Headers` that contains the requested headers. ([Fetch: CORS protocol][fetch-cors]; [Judgement: the CORS preflight permits each requested header](#cdsl-0065))

## TLS and mTLS

- <a id="cdsl-0041"></a>**CDSL-0041** Each listener with the TLS profile accepts only TLS 1.2 and TLS 1.3. ([CDS: Transaction Security][cds-transaction-security]; [CDS: Ciphers][cds-ciphers])
- <a id="cdsl-0042"></a>**CDSL-0042** With TLS 1.2, the only cipher suites are `TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256` and `TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384`. ([CDS: Ciphers][cds-ciphers]; [Judgement: two TLS 1.2 cipher suites](#cdsl-0066))
- <a id="cdsl-0043"></a>**CDSL-0043** A TLS-profile listener that does not use mTLS does not request a client certificate. ([CDS: Transaction Security][cds-transaction-security])
- <a id="cdsl-0044"></a>**CDSL-0044** An mTLS listener accepts only a client certificate that chains to the CA bundle that the service supplies. ([CDS: Certificate Trust Model][cds-cert-trust-model]; [CDS: Transaction Security][cds-transaction-security])
- <a id="cdsl-0045"></a>**CDSL-0045** For an mTLS listener, a service must supply the CDR CA bundle, containing the intermediate and the root. ([relying parties trust the CDR CA bundle](../../pki/DESIGN.md#pki-0013))
- <a id="cdsl-0046"></a>**CDSL-0046** For an mTLS listener, a service must supply a revocation check for client certificates. ([CDS: Certificate Validation][cds-cert-validation])
- <a id="cdsl-0047"></a>**CDSL-0047** When the service's revocation check fails, the mTLS listener refuses the client certificate. ([CDS: Certificate Validation][cds-cert-validation])
- <a id="cdsl-0084"></a>**CDSL-0084** When a client resumes a TLS session, the mTLS listener repeats the revocation check. For example, a client whose certificate is revoked after its first connection cannot resume the session. ([CDS: Certificate Validation][cds-cert-validation]; [Judgement: a revocation check at each TLS session resumption](#cdsl-0085))
- <a id="cdsl-0086"></a>**CDSL-0086** Performance: the mTLS listener stops each revocation check after at most 5 seconds. For example, the CRL check abandons a load from a CRL server that does not reply. ([Judgement: a limit of 5 seconds for a revocation check](#cdsl-0087))

## Certificate reload

A service supplies the server certificate of each TLS listener. The library uses a renewed certificate without a service restart.

- <a id="cdsl-0088"></a>**CDSL-0088** A service can supply a listener's server certificate as a certificate file and a key file in PEM, or as a certificate that the service replaces in memory. ([Judgement: a reload in the process (ADR 0032)][adr-0032])
- <a id="cdsl-0089"></a>**CDSL-0089** When the certificate file or the key file changes, the listener uses the new certificate for each new TLS handshake within 1 minute, without a restart. ([Judgement: a reload in the process (ADR 0032)][adr-0032]; [Judgement: the last valid certificate stays in use](#cdsl-0094))
- <a id="cdsl-0090"></a>**CDSL-0090** When the service replaces a certificate in memory, the listener uses it for each new TLS handshake. ([Judgement: a reload in the process (ADR 0032)][adr-0032])
- <a id="cdsl-0091"></a>**CDSL-0091** An open connection keeps the certificate from its handshake. ([RFC 8446, section 4.4.2][rfc8446-cert])
- <a id="cdsl-0092"></a>**CDSL-0092** When the changed files do not contain a matching certificate and key, the listener keeps the last valid certificate and reads the files again at the next check. For example, the key file changed but the certificate file still holds the earlier certificate. ([Judgement: the last valid certificate stays in use](#cdsl-0094))
- <a id="cdsl-0093"></a>**CDSL-0093** Telemetry: when a listener starts to use a new certificate, the library logs the serial number and the expiry time of the certificate. When the changed files do not contain a valid certificate, it logs a warning. ([Judgement: the last valid certificate stays in use](#cdsl-0094))

## CRL check

These rules apply to a service that uses the CRL check of the library as its revocation check.

- <a id="cdsl-0048"></a>**CDSL-0048** The CRL check uses the CRL at each HTTP or HTTPS CRL distribution point in the certificate. ([CDS: Certificate Validation][cds-cert-validation]; [RFC 5280, section 4.2.1.13][rfc5280-crldp])
- <a id="cdsl-0049"></a>**CDSL-0049** When the certificate is on the CRL, the CRL check fails. ([CDS: Certificate Validation][cds-cert-validation])
- <a id="cdsl-0050"></a>**CDSL-0050** The CRL check uses only a CRL that a certificate in the CA bundle signed, and only before the CRL's next update. ([CDS: Certificate Validation][cds-cert-validation]; [RFC 5280, section 5.1.2.5][rfc5280-next-update])
- <a id="cdsl-0051"></a>**CDSL-0051** When the CRL check has no usable CRL, it fails. ([Judgement: refuse a certificate with an unknown revocation status](#cdsl-0067))
- <a id="cdsl-0052"></a>**CDSL-0052** When the last CRL that the CRL check loaded is older than the maximum age, the CRL check loads it again. ([Judgement: a maximum CRL age of 1 minute](#cdsl-0068))
- <a id="cdsl-0053"></a>**CDSL-0053** The default maximum age is 1 minute. ([Judgement: a maximum CRL age of 1 minute](#cdsl-0068))
- <a id="cdsl-0054"></a>**CDSL-0054** With a maximum age of 0, the CRL check loads the CRL at every check. ([Judgement: a maximum CRL age of 1 minute](#cdsl-0068))
- <a id="cdsl-0055"></a>**CDSL-0055** When a load fails and the last CRL is before its next update, the CRL check uses the last CRL. ([RFC 5280, section 5.1.2.5][rfc5280-next-update]; [Judgement: the last CRL stays in use after a failed load](#cdsl-0069))
- <a id="cdsl-0056"></a>**CDSL-0056** When the CRL check uses the last CRL after a failed load, it loads the CRL again after the maximum age or 1 minute, whichever is longer. ([Judgement: the last CRL stays in use after a failed load](#cdsl-0069))
- <a id="cdsl-0057"></a>**CDSL-0057** Telemetry: when the CRL check uses the last CRL after a failed load, it logs a warning. ([Judgement: the last CRL stays in use after a failed load](#cdsl-0069))
- <a id="cdsl-0058"></a>**CDSL-0058** While the CRL server is reachable, a revocation takes effect within the maximum age. ([Judgement: a maximum CRL age of 1 minute](#cdsl-0068))

## Judgements

### <a id="cdsl-0059"></a>CDSL-0059 400 for a version value that is not valid, as the CDS says

- Kind: conflict
- Basis: Step 1. The CDS specifies 400 ([CDS: Invalid Version][cds-error-400-invalid-version]). A DSB guide says that 406 is also suitable ([CDR Support: Error scenarios and responses][support-error-scenarios]).
- Reason: The CDS is the first source.

### <a id="cdsl-0060"></a>CDSL-0060 Only decimal digits in a version header, with leading zeros

- Kind: choice
- Basis: Step 2. The CDS requires a positive integer ([CDS: Invalid Version][cds-error-400-invalid-version]). Leading zeros are valid ([CDR Support: Allowed values for x-v and x-min-v][support-version-values]).
- Reason: A sign or a space is not a usual integer format, and a very large version is still a positive integer.

### <a id="cdsl-0061"></a>CDSL-0061 The interaction ID on each CDS API

- Kind: choice
- Basis: Step 3.3. The CDS requires the header on authenticated APIs only ([CDS: HTTP Headers][cds-http-headers]).
- Reason: One behaviour for all APIs is simpler, and it helps tracing across participants.

### <a id="cdsl-0062"></a>CDSL-0062 No meta object in an error

- Kind: choice
- Basis: Step 3.3. An error's `meta` object is optional ([CDS: Error Codes][cds-error-codes]).
- Reason: The services use only standard CDS error codes, so the object would have no content.

### <a id="cdsl-0063"></a>CDSL-0063 An empty page parameter is absent

- Kind: choice
- Basis: Step 3.3. The CDS does not say what an empty parameter value means ([CDS: Pagination][cds-pagination]).
- Reason: Both parameters are optional, and a client that builds a query from a form can send a name with no value.

### <a id="cdsl-0064"></a>CDSL-0064 422 for a page out of range, as the CDS says

- Kind: conflict
- Basis: Step 1. The CDS says that the code must be supported ([CDS: Invalid Page][cds-error-422-invalid-page]). A DSB guide also permits 200 and 400 ([CDR Support: Error scenarios and responses][support-error-scenarios]). The Register OpenAPI specification lists no 422 for Get Data Holder Brands, but it lists no other code either.
- Reason: The CDS is the first source.

### <a id="cdsl-0065"></a>CDSL-0065 The CORS preflight permits each requested header

- Kind: choice
- Basis: Step 3.1. The CDS requires that CORS protections are disabled on unauthenticated APIs ([CDS: CORS][cds-cors]). The DSB guidance lists a minimum set of headers ([CDR Support: CORS support][support-cors]). The production Register also permits the requested headers.
- Reason: The requested headers always include the minimum-list headers that the client sends. An allowlist blocks a page that sends a harmless header and protects nothing.

### <a id="cdsl-0066"></a>CDSL-0066 Two TLS 1.2 cipher suites

- Kind: choice
- Basis: Step 1. The CDS permits only the suites that [FAPI 1.0 Advanced, section 8.5][fapi-tls] permits and that [BCP 195][bcp195] recommends ([CDS: Ciphers][cds-ciphers]). Observed on 2026-10-03: the production public API of the Register also accepts `ECDHE-RSA-AES128-SHA256`, which the CDS does not permit.
- Reason: With an RSA key, only these two suites are in both lists, so a client that works with the lab also works with production.

### <a id="cdsl-0067"></a>CDSL-0067 Refuse a certificate with an unknown revocation status

- Kind: choice
- Basis: Step 2. The CDS requires the check ([CDS: Certificate Validation][cds-cert-validation]), and does not say what to do when the check cannot be done. When revocation information cannot be obtained, the relying party must "either reject use of the certificate, or make an informed decision to accept the risk" ([ACCC CP, section 4.9.6][accc-cp]).
- Reason: Accepting the certificate would let a revoked client connect when the CRL server is down. The status is unknown only when no CRL can be used ([the last CRL after a failed load](#cdsl-0055)).

### <a id="cdsl-0068"></a>CDSL-0068 A maximum CRL age of 1 minute

- Kind: choice
- Basis: Step 2. The CDS sets no time ([CDS: Certificate Validation][cds-cert-validation]). The relying party decides how often it fetches new revocation data ([ACCC CP, section 4.9.6][accc-cp]).
- Reason: A revocation must take effect quickly, and a burst of connections must cause only one load.

### <a id="cdsl-0069"></a>CDSL-0069 The last CRL stays in use after a failed load

- Kind: choice
- Basis: Step 3.2. A CRL is valid until its next update ([RFC 5280, section 5.1.2.5][rfc5280-next-update]).
- Reason: When the Register serves the CRL ([ADR 0022][adr-0022]), a short Register outage would otherwise stop all mTLS clients. A request to an unresponsive CRL server can take 5 seconds, so a load at every connection would delay every handshake. The warning shows the outage, because the clients do not see it.

### <a id="cdsl-0076"></a>CDSL-0076 Header/Invalid for an Accept header that permits no JSON

- Kind: choice
- Basis: Step 3.3. The CDS requires 406 for an unacceptable `Accept` value ([CDS: Request Headers][cds-request-headers]; [CDS: HTTP Response Codes][cds-http-response-codes]), but its error list names no code for this 406. `Header/Invalid` is the CDS code for a header value that the standards do not permit ([CDS: Invalid Header][cds-error-400-header-invalid]).
- Reason: `Header/Invalid` with the header name as the `detail` tells the client which header to change, and `Header/UnsupportedVersion` applies only to a version.

### <a id="cdsl-0077"></a>CDSL-0077 An empty Accept header is absent

- Kind: choice
- Basis: Step 3.3. The CDS specifies the default media type for an absent `Accept` header ([CDS: Request Headers][cds-request-headers]) but sets no rule for an empty value.
- Reason: An HTTP library can send an empty header when the client sets no value, and the client then expects the default media type.

### <a id="cdsl-0078"></a>CDSL-0078 The Accept header before the version headers

- Kind: choice
- Basis: Step 3.3. The CDS specifies 406 for an `Accept` header and for a version, but sets no order for the checks ([CDS: HTTP Response Codes][cds-http-response-codes]).
- Reason: No version of the endpoint can return a response that the `Accept` header permits, so the client must change the `Accept` header first, even when it also changes its versions.

### <a id="cdsl-0083"></a>CDSL-0083 GeneralError/Expected for a method that the path does not support

- Kind: choice
- Basis: Step 3.3. The CDS requires 405 for a method that the resource does not support ([CDS: HTTP Response Codes][cds-http-response-codes]), but its error list names no code for 405. `GeneralError/Expected` is the CDS code for an expected error that no specific code covers ([CDS: Expected Error][cds-error-4xx-expected]).
- Reason: The client receives the CDS error format for every error from a CDS API. `Resource/NotFound` is wrong because the path exists.

### <a id="cdsl-0085"></a>CDSL-0085 A revocation check at each TLS session resumption

- Kind: choice
- Basis: Step 3.2. A resumed TLS session reuses the first handshake's authentication and sends no new certificate ([RFC 8446, section 2.2][rfc8446-resumption]). A TLS 1.3 ticket can be valid for 7 days ([RFC 8446, section 4.6.1][rfc8446-ticket]).
- Reason: Without the check, a client can use a revoked certificate until its ticket expires. The repeated check needs no new CRL, because [the CRL check loads the CRL again only after the maximum age](#cdsl-0052).

### <a id="cdsl-0087"></a>CDSL-0087 A limit of 5 seconds for a revocation check

- Kind: choice
- Basis: Step 3.3. The CDS sets no time for the check ([CDS: Certificate Validation][cds-cert-validation]).
- Reason: An unresponsive CRL server must not hold a TLS handshake open indefinitely. The CRL check then uses [the last CRL after a failed load](#cdsl-0055), or refuses the certificate.

### <a id="cdsl-0094"></a>CDSL-0094 The last valid certificate stays in use

- Kind: choice
- Basis: Step 3.2. Kubernetes updates all files of a mounted Secret in one step ([Kubernetes: Secrets as files][k8s-secret-files]), but a file on a host can change one file at a time.
- Reason: A listener with no valid certificate refuses every handshake. The last certificate is valid until it expires, so a short mismatch between the files costs nothing.

## Withdrawn

None.

[adr-0022]: ../../docs/adr/0022-run-the-mock-cdr-intermediate-ca-in-the-register.md
[adr-0032]: ../../docs/adr/0032-issue-each-cdr-certificate-of-a-deployment-through-the-register-and-renew-it-with-no-manual-step.md
[k8s-secret-files]: https://kubernetes.io/docs/concepts/configuration/secret/#using-secrets-as-files-from-a-pod
[cds-http-headers]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#http-headers
[cds-request-headers]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#request-headers
[cds-http-response-codes]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#http-response-codes
[cds-error-400-header-invalid]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-400-header-invalid
[cds-error-404-not-found]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-404-resource-not-found
[cds-error-4xx-expected]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-4xx-expected-error
[cds-error-codes]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-codes
[cds-error-400-header-missing]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-400-header-missing
[cds-error-400-invalid-version]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-400-header-invalid-version
[cds-error-406-unsupported-version]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-406-header-unsupported-version
[cds-error-400-field-invalid]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-400-field-invalid
[cds-error-400-invalid-page-size]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-400-field-invalid-page-size
[cds-error-422-invalid-page]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-422-field-invalid-page
[cds-error-5xx-unexpected]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-5xx-unexpected-error
[cds-pagination]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#pagination
[cds-payload-conventions]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#payload-conventions
[cds-get-transactions]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-transactions-for-account
[cds-cors]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cors
[cds-transaction-security]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#transaction-security
[cds-ciphers]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#ciphers
[cds-cert-trust-model]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#certificate-trust-model
[accc-cp]: https://www.cdr.gov.au/sites/default/files/2025-08/ACCC-Certificate-Policy-v1.04-published-27-August-2025.pdf
[cds-cert-validation]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#certificate-validation
[support-error-scenarios]: https://cdr-support.zendesk.com/hc/en-us/articles/5729181240591
[support-version-values]: https://cdr-support.zendesk.com/hc/en-us/articles/900004807083
[support-cors]: https://cdr-support.zendesk.com/hc/en-us/articles/900003054706
[fetch-cors]: https://fetch.spec.whatwg.org/#http-cors-protocol
[fapi-tls]: https://openid.net/specs/openid-financial-api-part-2-1_0.html#tls-considerations
[bcp195]: https://www.rfc-editor.org/rfc/rfc9325#section-4.2
[rfc9110-accept]: https://www.rfc-editor.org/rfc/rfc9110#section-12.5.1
[rfc9110-quality]: https://www.rfc-editor.org/rfc/rfc9110#section-12.4.2
[rfc9110-405]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.6
[rfc9110-head]: https://www.rfc-editor.org/rfc/rfc9110#section-9.3.2
[rfc4122]: https://www.rfc-editor.org/rfc/rfc4122
[rfc5280-crldp]: https://www.rfc-editor.org/rfc/rfc5280#section-4.2.1.13
[rfc5280-next-update]: https://www.rfc-editor.org/rfc/rfc5280#section-5.1.2.5
[rfc8446-resumption]: https://www.rfc-editor.org/rfc/rfc8446#section-2.2
[rfc8446-ticket]: https://www.rfc-editor.org/rfc/rfc8446#section-4.6.1
[rfc8446-cert]: https://www.rfc-editor.org/rfc/rfc8446#section-4.4.2
