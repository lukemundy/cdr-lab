# Fixed file library

The fixed file library serves a file that does not change while the process runs, for example a stylesheet, a font or a logo. The data holder uses it for the brand files and for the consumer pages' styles and fonts. The service supplies the file, its content type and the paths.

## Context

```mermaid
flowchart LR
  browser["Browser<br>[External system]"]
  service["Lab service<br>[External system]"]
  library["Fixed file library<br>[System]"]

  browser -- "Fetches a fixed file<br>HTTP or HTTPS" --> library
  service -- "Supplies the file and its content type<br>Go calls" --> library

  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class library system
  class browser,service external
```

## Library specifications

None.

## Goals

- A browser receives a new version of a fixed file after a service restart, without a change of path.
- A browser that holds the current version receives a small response.
- A browser uses each file only as the type that the service declares.

## Non-goals

- The file paths, each file's listener and authentication. The service's specification covers them.
- Checks on a file, for example the size of a logo. The service's specification covers them.

## Caching

- <a id="asset-0001"></a>**ASSET-0001** Each response carries `Cache-Control: no-cache` and an `ETag` derived from the file's content. A request with an `If-None-Match` that matches the `ETag` receives 304. ([RFC 9111, section 5.2.2.4][rfc9111-no-cache]; [RFC 9110, section 13.1.2][rfc9110-if-none-match]; [Judgement: the browser asks again each time](#asset-0002))

## Headers

- <a id="asset-0003"></a>**ASSET-0003** Each response carries the `Content-Type` that the service supplies for the file, and `X-Content-Type-Options: nosniff`. ([OWASP ASVS 5.0, V3.4][asvs-v3])
- <a id="asset-0004"></a>**ASSET-0004** The response carries the `Content-Security-Policy` that the service supplies for the file. When the service supplies no policy, the response carries no `Content-Security-Policy`. ([Judgement: the service supplies each file's Content-Security-Policy](#asset-0005))

## Judgements

### <a id="asset-0002"></a>ASSET-0002 The browser asks again each time

- Kind: choice
- Basis: Step 3.2. `no-cache` makes a cache validate the stored response before each use ([RFC 9111, section 5.2.2.4][rfc9111-no-cache]).
- Reason: The file names contain no content hash, so a browser must not keep a file after a new version starts. The `ETag` keeps the answer small when the file has not changed.

### <a id="asset-0005"></a>ASSET-0005 The service supplies each file's Content-Security-Policy

- Kind: choice
- Basis: Step 3.2. A browser applies a policy to a document, for example an SVG file that it opens directly ([MDN: Content-Security-Policy][mdn-csp]).
- Reason: Only the service knows which files can be documents, and the policy that each one needs. For example, an SVG logo needs a policy, but a stylesheet needs none.

## Withdrawn

None.

[asvs-v3]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x12-V3-Web-Frontend-Security.md
[mdn-csp]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy
[rfc9110-if-none-match]: https://www.rfc-editor.org/rfc/rfc9110#section-13.1.2
[rfc9111-no-cache]: https://www.rfc-editor.org/rfc/rfc9111#section-5.2.2.4
