# Host allowlist library

The `Host` allowlist library refuses a request whose `Host` header is not in an allowlist, so that DNS rebinding fails. The [web UI library](../consolehttp/DESIGN.md) and the [operator interface library](../operatorhttp/DESIGN.md) use it. This specification defines the format of an allowlist's values and how they are compared. The library that uses it defines the setting and the refusal.

## Context

```mermaid
flowchart LR
  client["Client of a lab interface<br>[External system]"]
  user["Web UI library or operator interface library<br>[External system]"]
  library["Host allowlist library<br>[System]"]

  user -- "Supplies the allowlist<br>Go calls" --> library
  client -- "Sends a request with a Host header<br>HTTP" --> library

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class library system
  class client,user external
```

## Library specifications

| Library | Specification |
|---|---|
| `pkg/platform/httproute` | None. |
| `pkg/platform/problem` | [Problem details library](../problem/DESIGN.md) |

## Goals

- One value format for every `Host` allowlist in the lab.
- One comparison of the `Host` header with an allowlist.

## Non-goals

- The name and default of each setting. The [web UI library](../consolehttp/DESIGN.md) and the [operator interface library](../operatorhttp/DESIGN.md) define them.
- The response to a request that the allowlist refuses. The library that uses the allowlist defines it.

## Values

- <a id="host-0001"></a>**HOST-0001** Each allowlist value is a `Host` header value in one of these forms. ([RFC 9110, section 7.2][rfc9110-host])
  - a host and a port, for example `127.0.0.1:8080`
  - a host without a port, for a client that uses its scheme's default port, for example through a TLS proxy
- <a id="host-0002"></a>**HOST-0002** Comparing the `Host` header with a value ignores letter case. For example, `LOCALHOST:8080` matches `localhost:8080`. ([RFC 3986, section 3.2.2][rfc3986-host])
- <a id="host-0003"></a>**HOST-0003** An allowlist's setting lists its values separated by commas. The library ignores the spaces around each value. For example, `127.0.0.1:8080, localhost:8080` holds two values. ([Judgement: values separated by commas](#host-0004))

## Judgements

### <a id="host-0004"></a>HOST-0004 Values separated by commas

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC sets a rule for a lab setting. An environment variable has one string value ([POSIX: Environment Variables][posix-env]).
- Reason: A comma cannot appear in a `Host` header value, so it separates values without an escape. Spaces around a value are a common typing error.

## Withdrawn

None.

[posix-env]: https://pubs.opengroup.org/onlinepubs/9799919799/basedefs/V1_chap08.html
[rfc3986-host]: https://www.rfc-editor.org/rfc/rfc3986#section-3.2.2
[rfc9110-host]: https://www.rfc-editor.org/rfc/rfc9110#section-7.2
