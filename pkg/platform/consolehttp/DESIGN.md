# Web UI library

The web UI library serves a [web UI](../../../docs/spec/glossary.md#web-ui) and its API as one group of routes on a listener. The lab services use it for the operator consoles of the Register and the data holder, for the online bank site of the data holder, and for the web app of the data recipient. It provides the web UI routes' browser security, the cache headers, the routes of the UI and its API, and the API's list parameters. Each service supplies the UI, the API operations and the setting names.

## Context

```mermaid
flowchart LR
  person["Lab operator or consumer<br>[Person]"]
  service["Lab service<br>[External system]"]
  library["Web UI library<br>[System]"]

  person -- "Uses the web UI and its API<br>HTTP or HTTPS" --> library
  service -- "Supplies the UI, the API operations and the settings<br>Go calls" --> library

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class person person
  class library system
  class service external
```

## Library specifications

| Library | Specification |
|---|---|
| `pkg/platform/hostallowlist` | [Host allowlist library](../hostallowlist/DESIGN.md) |
| `pkg/platform/httproute` | None. |
| `pkg/platform/problem` | [Problem details library](../problem/DESIGN.md) |

## Goals

- One set of browser security rules for every lab web UI.
- One set of cache rules and routes for every lab web UI.
- One page parameter format for every list in a web UI API.

## Non-goals

- TLS, login and cookies. Each service's specification covers them. For example, the operator consoles use plain HTTP, and the online bank site uses TLS and a session cookie.
- The format of the `Host` allowlist values, and how they are compared. The [Host allowlist library](../hostallowlist/DESIGN.md) covers them.
- The format of a problem details body. The [problem details library](../problem/DESIGN.md) covers it.
- Each API's operations, the total of a list and the other query parameters. Each service's specification covers them.
- The brand files that a service serves with the web UI.
- The other groups of routes on the listener, and their paths. Each service's specification covers them.

## Listener and allowlist

- <a id="cnsl-0001"></a>**CNSL-0001** The web UI and its API are one group of routes on one listener, so they have one origin. The listener can also serve other groups of routes. ([ADR 0014][adr-0014]; [Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="cnsl-0002"></a>**CNSL-0002** The web UI is off when its setting is unset or false, and on when the setting is true. For example, the Register console is on when `CONSOLE_ENABLED` is `true`. ([Judgement: the web UI is off by default](#cnsl-0018))
- <a id="cnsl-0003"></a>**CNSL-0003** When the web UI is on, its `Host` allowlist setting is required and has no default. ([Judgement: a Host allowlist with no default](#cnsl-0019))
- <a id="cnsl-0004"></a>**CNSL-0004** The web UI routes refuse every request, with any method, whose `Host` header is not in the allowlist. The response is 403 with a problem details body. ([Vite advisory GHSA-vg6x-rcgg-rjx6][vite-dns-rebinding]; [Judgement: a Host allowlist with no default](#cnsl-0019))

## Browser security

- <a id="cnsl-0005"></a>**CNSL-0005** When the browser signals that a request is cross-origin, the web UI routes refuse every method other than GET, HEAD and OPTIONS. The browser signals this with a `Sec-Fetch-Site` other than `same-origin` or `none`, or with an `Origin` that is not the host. The response is 403 with a problem details body. ([Go: CrossOriginProtection][go-cop]; [OWASP: CSRF Prevention][owasp-csrf])
- <a id="cnsl-0006"></a>**CNSL-0006** The web UI's responses carry no CORS headers, so a browser permits no cross-origin request. ([OWASP ASVS 5.0, V3.4.2][asvs-v3])
- <a id="cnsl-0007"></a>**CNSL-0007** Each web UI response carries these headers. ([OWASP ASVS 5.0, V3.4][asvs-v3]; [RFC 9700, section 4.16][rfc9700-clickjacking]; [Judgement: a strict CSP with Trusted Types](#cnsl-0020))
  - `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; require-trusted-types-for 'script'`
  - `X-Content-Type-Options: nosniff`
  - `Referrer-Policy: no-referrer`
  - `Cross-Origin-Opener-Policy: same-origin`

## Caching

- <a id="cnsl-0008"></a>**CNSL-0008** Each API response carries `Cache-Control: no-store`. ([RFC 9111][rfc9111]; [Judgement: no-store for the API, no-cache for the page and immutable assets](#cnsl-0021))
- <a id="cnsl-0009"></a>**CNSL-0009** The HTML page, and each web UI file that is not under the path `/assets/`, carries `Cache-Control: no-cache`. For example, `/favicon.svg` carries `no-cache`. ([RFC 9111][rfc9111]; [Judgement: no-store for the API, no-cache for the page and immutable assets](#cnsl-0021))
- <a id="cnsl-0010"></a>**CNSL-0010** Each file under the path `/assets/` carries `Cache-Control: public, max-age=31536000, immutable`. A web UI must put only files with a content hash in their name under this path. ([RFC 9111][rfc9111]; [Judgement: no-store for the API, no-cache for the page and immutable assets](#cnsl-0021))

## Routes

- <a id="cnsl-0011"></a>**CNSL-0011** The API is under the path `/api/`. ([Judgement: one prefix for the API](#cnsl-0022))
- <a id="cnsl-0012"></a>**CNSL-0012** A request under `/api/` whose path and method are not an API operation returns 404 with a problem details body. For example, `GET /api/unknown` returns 404. ([RFC 9110, section 15.5.5][rfc9110-404])
- <a id="cnsl-0013"></a>**CNSL-0013** A GET for a path that is not under `/api/`, is not a web UI file and does not belong to a different group of routes returns the HTML page. The web UI then shows its own route or its "not found" page. For example, on the internal listener, `GET /readyz` and `GET /v1/unknown` do not return the HTML page. ([Judgement: the web UI routes in the browser](#cnsl-0023); [Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="cnsl-0027"></a>**CNSL-0027** A request for a web UI path with a method other than GET or HEAD receives 405 with `Allow: GET, HEAD` and a problem details body. For example, `POST /data-recipients` receives 405. ([RFC 9110, section 15.5.6][rfc9110-405])
- <a id="cnsl-0028"></a>**CNSL-0028** A HEAD request for a web UI path receives the headers of the GET response, without a body. ([RFC 9110, section 9.3.2][rfc9110-head])

## Lists

- <a id="cnsl-0014"></a>**CNSL-0014** A list in the API takes the page from the query parameter `page` and the page size from the query parameter `pageSize`. ([Judgement: page parameters, not the CDS pagination](#cnsl-0024))
- <a id="cnsl-0015"></a>**CNSL-0015** By default the page is 1 and the page size is 25. The page size is at most 100. ([Judgement: a page size of 25 by default and 100 at most](#cnsl-0025))
- <a id="cnsl-0016"></a>**CNSL-0016** When `page` or `pageSize` is not an integer of 1 or more, the response is 400, as it is for a `pageSize` above 100. For example, `page=0` returns 400. ([Judgement: page parameters, not the CDS pagination](#cnsl-0024))
- <a id="cnsl-0017"></a>**CNSL-0017** An empty value for `page`, `pageSize`, `sort`, `order` or a filter is treated as an absent parameter. For example, `sort=` selects the default sort. ([Judgement: an empty value is absent](#cnsl-0026))
- <a id="cnsl-0029"></a>**CNSL-0029** When `sort`, `order` or a filter has a value that the list does not accept, the response is 400. For example, `order` accepts only `asc` and `desc`, so `order=up` returns 400. ([Judgement: a list value that the list does not accept is refused](#cnsl-0030))

## Judgements

### <a id="cnsl-0018"></a>CNSL-0018 The web UI is off by default

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC sets a rule for a lab web UI. [ADR 0014][adr-0014] defines the web UIs.
- Reason: A production service has no such UI, so a deployment must not get one without an explicit setting.

### <a id="cnsl-0019"></a>CNSL-0019 A Host allowlist with no default

- Kind: choice
- Basis: Step 3.2. A plain HTTP server that does not check the `Host` header is open to DNS rebinding ([Vite advisory GHSA-vg6x-rcgg-rjx6][vite-dns-rebinding]). The `Host` header carries the request's host and port ([RFC 9110, section 7.2][rfc9110-host]).
- Reason: With DNS rebinding, a web page can send a same-origin request that the cross-origin check does not refuse, because the `Origin` and the `Host` match. A default would be the value of one deployment, so the setting is required. 403 is also the status for refusing a cross-origin change.

### <a id="cnsl-0020"></a>CNSL-0020 A strict CSP with Trusted Types

- Kind: choice
- Basis: Step 3.2. A nonce or a hash in a policy is for pages that contain inline scripts ([web.dev: Strict CSP][strict-csp]). All three browser engines support Trusted Types ([MDN compatibility data][bcd-trusted-types]).
- Reason: The UI build contains no inline script, so `script-src 'self'` needs no nonce or hash. Trusted Types stop a script that assigns an HTML string.

### <a id="cnsl-0021"></a>CNSL-0021 No-store for the API, no-cache for the page and immutable assets

- Kind: choice
- Basis: Step 3.2. [RFC 9111][rfc9111] defines `no-store` and `no-cache`, and [RFC 8246][rfc8246] defines `immutable`.
- Reason: The user always sees current data, a new build of the UI loads at once, and a file with a hash in its name never changes.

### <a id="cnsl-0022"></a>CNSL-0022 One prefix for the API

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC sets a rule for a lab web UI.
- Reason: One prefix separates the API from the UI's paths, so the UI can use every other path for its own routes.

### <a id="cnsl-0023"></a>CNSL-0023 The web UI routes in the browser

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC sets a rule for a lab web UI. [ADR 0014][adr-0014] specifies a single-page application.
- Reason: The UI finds its route from the path, so a link to a UI page works when the browser loads it directly.

### <a id="cnsl-0024"></a>CNSL-0024 Page parameters, not the CDS pagination

- Kind: choice
- Basis: Step 3.3. The [CDS pagination][cds-pagination] is for the CDR APIs.
- Reason: A web UI's API is not a CDR API, and a page and a page size in the request are simpler for the UI.

### <a id="cnsl-0025"></a>CNSL-0025 A page size of 25 by default and 100 at most

- Kind: choice
- Basis: Step 3.3. The CDS default page size is also 25 ([CDS: Pagination][cds-pagination]).
- Reason: 25 rows fit a desktop screen at compact density, and a maximum keeps each response small.

### <a id="cnsl-0026"></a>CNSL-0026 An empty value is absent

- Kind: choice
- Basis: Step 3.2. A form sends a field without a value as a parameter with an empty value ([HTML: Constructing the entry list][html-form-entry-list]).
- Reason: This is the usual HTTP behaviour, and a link from a form with an empty field then still works.

### <a id="cnsl-0030"></a>CNSL-0030 A list value that the list does not accept is refused

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC sets a rule for a lab web UI. 400 is the status for a request that the server does not process because of a client error ([RFC 9110, section 15.5.1][rfc9110-400]).
- Reason: A client that sends a wrong value receives an error, not a list with a different sort or filter. The same rule applies to [an unknown field in a request body](../jsonhttp/DESIGN.md#body-0001).

## Withdrawn

None.

[adr-0014]: ../../../docs/adr/0014-web-uis-as-embedded-react-single-page-applications.md
[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[asvs-v3]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x12-V3-Web-Frontend-Security.md
[bcd-trusted-types]: https://github.com/mdn/browser-compat-data/blob/main/api/TrustedTypePolicyFactory.json
[cds-pagination]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#pagination
[go-cop]: https://pkg.go.dev/net/http#CrossOriginProtection
[html-form-entry-list]: https://html.spec.whatwg.org/multipage/form-control-infrastructure.html#constructing-the-form-data-set
[owasp-csrf]: https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html
[rfc9110-400]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.1
[rfc9110-404]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.5
[rfc9110-405]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.6
[rfc9110-head]: https://www.rfc-editor.org/rfc/rfc9110#section-9.3.2
[rfc9110-host]: https://www.rfc-editor.org/rfc/rfc9110#section-7.2
[rfc9111]: https://www.rfc-editor.org/rfc/rfc9111
[rfc8246]: https://www.rfc-editor.org/rfc/rfc8246
[rfc9700-clickjacking]: https://www.rfc-editor.org/rfc/rfc9700.html#section-4.16
[strict-csp]: https://web.dev/articles/strict-csp
[vite-dns-rebinding]: https://github.com/vitejs/vite/security/advisories/GHSA-vg6x-rcgg-rjx6
