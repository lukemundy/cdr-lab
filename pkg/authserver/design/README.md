# Authorisation server library

The authorisation server library implements the lab's two CDR authorisation servers: the Register authorisation server and the data holder authorisation server. It serves the OpenID Provider configuration, the JWKS, client authentication, the token endpoint, the authorisation flow and the arrangement token endpoints. Each service supplies the library with its clients, keys, stores and consumer pages, and its own specification records these choices ([ADR 0001][adr-0001]).

## Context

```mermaid
flowchart LR
  consumer["Consumer<br>[Person]"]
  service["Register or data holder service<br>[External system]"]
  library["Authorisation server library<br>[System]"]
  recipient["Data recipient software product<br>[External system]"]

  service -- "Serves an authorisation server, and supplies its clients, keys and stores<br>Go API" --> library
  recipient -- "Authenticates and requests tokens<br>HTTPS, mTLS" --> library
  consumer -- "Authorises the data holder<br>HTTPS" --> library
  library -- "Fetches the client's keys<br>HTTPS" --> recipient

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class consumer person
  class library system
  class service,recipient external
```

## Areas

| Area | File | Summary |
|---|---|---|
| Configuration | [configuration.md](configuration.md) | Each server's OpenID Provider configuration, the JWKS and the signing keys. |
| Client authentication | [client-authentication.md](client-authentication.md) | The `private_key_jwt` client authentication at each endpoint that authenticates a client, and the JWT ID store. |
| Token endpoint | [token-endpoint.md](token-endpoint.md) | The grants, the client credentials token, the token response and errors, and access token verification. |
| Authorisation request | [authorisation-request.md](authorisation-request.md) | The pushed authorisation request, the request object, the authorisation endpoint, the authorisation response and the software product status checks. |
| Tokens of an arrangement | [tokens-of-an-arrangement.md](tokens-of-an-arrangement.md) | The authorisation code and refresh token grants, the ID token, introspection, token revocation and CDR arrangement revocation. |

## Library specifications

| Library | Specification |
|---|---|
| `pkg/cds` | [CDS HTTP library](../../cds/DESIGN.md) |
| `pkg/platform/jsonhttp` | [JSON body library](../../platform/jsonhttp/DESIGN.md) |

## Goals

- One implementation of each authorisation server rule that the Register and the data holder share.
- One judgement for each rule that the CDS leaves open, shared by both servers.
- One PostgreSQL JWT ID store for each service that must refuse a JWT ID it accepted before.

## Non-goals

- Registering a software product at a data holder, and registration management ([ADR 0009][adr-0009]). The data holder specification covers them.
- The clients, client certificates and statuses that each service supplies. Each service's specification covers them.
- Signing key storage and the steps of a key change. The service supplies the keys.
- The data holder's subject identifiers, arrangements and consumer pages. The data holder supplies them to the library.
- The resource APIs that accept an access token.

## Withdrawn

None.

[adr-0001]: ../../../docs/adr/0001-auth-server-library.md
[adr-0009]: ../../../docs/adr/0009-client-registration-outside-the-library.md
