# Mock data holder: Authorisation server

This area covers the data holder's own choices for its authorisation server: the OpenID Provider configuration, the JWKS, the browser base URI, signing keys, client authentication, the authorisation request and the subject identifier. The data holder serves the data holder authorisation server from the [authorisation server library](../../../pkg/authserver/design/README.md), which defines the rules for the [token endpoint](../../../pkg/authserver/design/token-endpoint.md), the [authorisation request](../../../pkg/authserver/design/authorisation-request.md), the [tokens of an arrangement](../../../pkg/authserver/design/tokens-of-an-arrangement.md), introspection and token revocation. [API standards](api-standards.md) lists the endpoints.

## OpenID Provider configuration and JWKS

The library defines the OpenID Provider configuration's [path](../../../pkg/authserver/design/configuration.md#auth-0001) and [fields](../../../pkg/authserver/design/configuration.md#auth-0004), and [the JWKS keys](../../../pkg/authserver/design/configuration.md#auth-0006).

- <a id="dh-0500"></a>**DH-0500** The issuer is the data holder's public base URI, which is the brand's `infosecBaseUri` on the Register. For example, the issuer of the lab's default preset brand is `https://wattle-bank:8081`. ([CDS: OpenID Provider Configuration endpoint][cds-oidc-config]; [Judgement: the issuer on the public listener](#dh-0530))
- <a id="dh-0501"></a>**DH-0501** The issuer is an `https` URL without a query or fragment. ([OpenID Connect Discovery, section 4.3][oidc-discovery-validation])
- <a id="dh-0502"></a>**DH-0502** The supported scopes are these. ([CDS: Scopes and Claims][cds-scopes-and-claims]; [CDS: Authorisation Scopes][cds-authorisation-scopes]; [Judgement: only the scopes of the APIs in scope](#dh-0531))
  - `openid`
  - `profile`
  - `cdr:registration`
  - `common:customer.basic:read`
  - `bank:accounts.basic:read`
  - `bank:accounts.detail:read`
  - `bank:transactions:read`
- <a id="dh-0503"></a>**DH-0503** The brand's `jwksEndpoint` on the Register is the OpenID Provider configuration's `jwks_uri`. ([CDS: Multi-Brand Support][cds-multi-brand]; [Judgement: one JWKS for the Register and the configuration](#dh-0532))

## Browser base URI

The consumer's browser can reach the public listener at a different base URI from the issuer. For example, in the lab the browser on the host reaches `wattle-bank` at `https://localhost:8181`, and the other participants reach it at `https://wattle-bank:8081`.

- <a id="dh-2669"></a>**DH-2669** The setting `BROWSER_BASE_URL` sets the browser base URI: the public listener's base URI for a consumer's browser. It is required and has no default. ([Judgement: a browser base URI for the authorisation endpoint](#dh-2673); [Judgement: no default for a value of one deployment](deployment.md#dh-1375))
- <a id="dh-2670"></a>**DH-2670** The OpenID Provider configuration's `authorization_endpoint` is on the browser base URI. The issuer and the configuration's other endpoints do not change. For example, the `jwks_uri` stays on the issuer. ([the authorisation endpoint on the browser base URI](../../../pkg/authserver/design/configuration.md#auth-0254); [Judgement: a browser base URI for the authorisation endpoint](#dh-2673))
- <a id="dh-2671"></a>**DH-2671** Each link, form action and redirect on the consumer pages is a relative URI or a URI on the browser base URI, and none is on the issuer. ([Judgement: a browser base URI for the authorisation endpoint](#dh-2673))
- <a id="dh-2672"></a>**DH-2672** The public listener serves the authorisation endpoint and the consumer pages for every `Host`. For example, a request to the issuer with the authorisation endpoint's path returns the same page as a request to the browser base URI. ([Judgement: a browser base URI for the authorisation endpoint](#dh-2673))

## Signing keys

The library defines [the signing algorithm](../../../pkg/authserver/design/configuration.md#auth-0009) and [the signing key size](../../../pkg/authserver/design/configuration.md#auth-0012).

- <a id="dh-0504"></a>**DH-0504** When the data holder starts without a signing key, it creates one. A restart [keeps the signing keys](non-functional-requirements.md#dh-0003). ([a distinct key ID for each signing key](../../../pkg/authserver/design/configuration.md#auth-0008); [Judgement: a signing key that the data holder creates](#dh-0533))

## Client authentication

The library defines [client authentication with `private_key_jwt`](../../../pkg/authserver/design/client-authentication.md#auth-0020) and when it refuses an assertion, for example [a `jti` it accepted before](../../../pkg/authserver/design/client-authentication.md#auth-0030).

- <a id="dh-0505"></a>**DH-0505** A software product's client ID is the one the data holder issued at its registration. ([the client ID of each client](../../../pkg/authserver/design/client-authentication.md#auth-0024); [a new client ID for each registration](registration.md#dh-0633))
- <a id="dh-0506"></a>**DH-0506** A client's JWKS URI is the `jwks_uri` in its registration. For example, the data holder validates [the assertion signature](../../../pkg/authserver/design/client-authentication.md#auth-0025) with the keys at that URI. ([the JWKS URI of each client](../../../pkg/authserver/design/client-authentication.md#auth-0024))

## Authorisation request

The library defines the pushed authorisation request, the request object and the authorisation endpoint.

- <a id="dh-0507"></a>**DH-0507** The authorisation server uses these values of a client's registration. ([the registration's grant types](../../../pkg/authserver/design/authorisation-request.md#auth-0064); [the request object signing algorithm](../../../pkg/authserver/design/authorisation-request.md#auth-0072); [the request's redirect URI](../../../pkg/authserver/design/authorisation-request.md#auth-0083); [the registration's scope](../../../pkg/authserver/design/authorisation-request.md#auth-0085); [the client assertion signing algorithm](../../../pkg/authserver/design/client-authentication.md#auth-0240))
  - `grant_types`
  - `scope`
  - `redirect_uris`
  - `request_object_signing_alg`
  - `token_endpoint_auth_signing_alg`
  - `jwks_uri`
- <a id="dh-0508"></a>**DH-0508** When the data holder refuses a request to the authorisation endpoint, [its error page](../../../pkg/authserver/design/authorisation-request.md#auth-0101) does not say which rule failed. ([RFC 6749, section 4.1.2.1][rfc6749-authorisation-errors]; [Judgement: no cause on the error page of the authorisation endpoint](#dh-0534))

## Subject identifier

The library defines the tokens of an arrangement. The data holder supplies [each authorisation's subject identifier](../../../pkg/authserver/design/tokens-of-an-arrangement.md#auth-0216), which is the ID token's `sub`.

- <a id="dh-0509"></a>**DH-0509** The `sub` is a pairwise identifier: for each pair of customer and sector identifier, the data holder creates and stores a random RFC 4122 version 4 UUID. ([CDS: Sub Claim][cds-sub-claim]; [DSB: standards-maintenance issue 480][dsb-issue-480]; [OpenID Connect Core, section 8.1][oidc-core-pairwise])
- <a id="dh-0510"></a>**DH-0510** The sector identifier is the host of the registration's `sector_identifier_uri`. ([OpenID Connect Core, section 8.1][oidc-core-pairwise])
- <a id="dh-0511"></a>**DH-0511** When the registration has no `sector_identifier_uri`, the sector identifier is the host of the `redirect_uris`. ([OpenID Connect Core, section 8.1][oidc-core-pairwise]; [Judgement: the redirect host, or the software product ID, as the sector identifier](#dh-0535))
- <a id="dh-0512"></a>**DH-0512** When the registration has no `sector_identifier_uri` and its `redirect_uris` span more than one host, the sector identifier is the software product ID. ([Judgement: the redirect host, or the software product ID, as the sector identifier](#dh-0535))
- <a id="dh-0513"></a>**DH-0513** A customer's `sub` is the same in every arrangement with the same sector identifier, even after the software product registers again. ([CDR Support: ID Permanence and PPID][support-ppid])

## Judgements

### <a id="dh-2673"></a>DH-2673 A browser base URI for the authorisation endpoint

- Kind: choice
- Basis: Step 3.3. OpenID Connect Discovery requires the issuer to be the prefix of the configuration's URL, and sets no rule for the `authorization_endpoint` host ([OpenID Connect Discovery, section 4.3][oidc-discovery-validation]). The browser follows only the `authorization_endpoint` and the consumer pages. In the lab, the browser on the host cannot resolve the compose service name, and the host port differs from the container port.
- Reason: A separate base URI for the browser lets a browser on the host complete an authorisation without changing any URI that a participant uses on the lab network. Every alternative changes each listener and URI in the lab, or needs a manual step on the host. In a cluster deployment, the browser base URI is the public base URI.

### <a id="dh-0530"></a>DH-0530 The issuer on the public listener

- Kind: conflict
- Basis: Step 1. OpenID Connect Discovery requires the `issuer` to be the URL prefix of the configuration ([section 4.3][oidc-discovery-validation]), and the configuration endpoint is on the public listener ([CDS: OpenID Provider Configuration endpoint][cds-oidc-config]). The CDS example puts the issuer on the mTLS host, which breaks that rule.
- Reason: The example is not normative, so the issuer is on the public listener and the mTLS endpoints are on a second listener.

### <a id="dh-0531"></a>DH-0531 Only the scopes of the APIs in scope

- Kind: choice
- Basis: Step 3.3. The CDS requires `openid` and `profile` ([CDS: Scopes and Claims][cds-scopes-and-claims]).
- Reason: A scope with no API produces an authorisation that discloses nothing. The data holder adds a scope together with the first API that needs it.

### <a id="dh-0532"></a>DH-0532 One JWKS for the Register and the configuration

- Kind: choice
- Basis: Step 3.3. The CDS permits a `jwksEndpoint` on the Register that differs from the configuration's `jwks_uri` ([CDS: Multi-Brand Support][cds-multi-brand]).
- Reason: A single key set is the simplest option.

### <a id="dh-0533"></a>DH-0533 A signing key that the data holder creates

- Kind: choice
- Basis: Step 3.3. The CDS does not say how a data holder obtains its signing key ([CDS: JSON Web Key Set endpoint][cds-jwks-endpoint]).
- Reason: The key must survive a restart, and [the repository contains no private key](non-functional-requirements.md#dh-0009). The lab database is not encrypted.

### <a id="dh-0534"></a>DH-0534 No cause on the error page of the authorisation endpoint

- Kind: choice
- Basis: Step 3.3. RFC 6749 says that the authorisation server informs the resource owner of the error, but defines no content ([section 4.1.2.1][rfc6749-authorisation-errors]).
- Reason: The consumer cannot correct a fault in the software product's request.

### <a id="dh-0535"></a>DH-0535 The redirect host, or the software product ID, as the sector identifier

- Kind: conflict
- Basis: Step 3.2. OpenID Connect requires a `sector_identifier_uri` for redirect URIs with more than one host ([section 8.1][oidc-core-pairwise]), but the CDS marks the SSA claim as optional ([CDS: SSA Definition][cds-ssa-definition]).
- Reason: The software product ID gives one software product a stable `sub` that no other software product receives.

[cds-oidc-config]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#openid-provider-configuration-endpoint
[oidc-discovery-validation]: https://openid.net/specs/openid-connect-discovery-1_0.html#ProviderConfigurationValidation
[cds-scopes-and-claims]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#scopes-and-claims
[cds-authorisation-scopes]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#authorisation-scopes
[cds-multi-brand]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#multi-brand-support-separate-issuers-for-data-holder-brands
[rfc6749-authorisation-errors]: https://www.rfc-editor.org/rfc/rfc6749#section-4.1.2.1
[cds-sub-claim]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#sub-claim
[dsb-issue-480]: https://github.com/ConsumerDataStandardsAustralia/standards-maintenance/issues/480
[oidc-core-pairwise]: https://openid.net/specs/openid-connect-core-1_0.html#PairwiseAlg
[support-ppid]: https://cdr-support.zendesk.com/hc/en-us/articles/5505351487631
[cds-jwks-endpoint]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#json-web-key-set-endpoint
[cds-ssa-definition]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#ssa-definition
