# JSON body library

The JSON body library reads JSON request bodies and writes JSON response bodies. The operator interfaces, the console APIs and the site API read their request bodies with it, and the CDR APIs and the authorisation servers write some response bodies with it. This specification defines which request bodies the library refuses. Each service defines the response to a refusal.

## Context

```mermaid
flowchart LR
  client["Client of a lab interface<br>[External system]"]
  service["Lab service<br>[External system]"]
  library["JSON body library<br>[System]"]

  client -- "Sends a JSON request body<br>HTTP" --> library
  library -- "Returns the decoded body or the refusal<br>Go calls" --> service

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class library system
  class client,service external
```

## Library specifications

None.

## Goals

- One rule for an unknown field in a lab interface's JSON request body.
- One rule for a JSON request body that contains more than one value.
- One content type for a lab interface's JSON response body.

## Non-goals

- The status code and problem details of a refusal. Each service's specification covers them.
- The size limit of a request body. Each service's specification covers it.
- The request bodies of the data holder's CDR APIs. The data holder specification covers them.

## Request bodies

- <a id="body-0001"></a>**BODY-0001** A JSON request body that contains a field the operation does not accept is invalid. For example, a body with a `pasword` field is invalid when the operation accepts a `password` field. ([Judgement: an unknown field is not valid](#body-0003))
- <a id="body-0002"></a>**BODY-0002** A request body with a JSON value after its first JSON value is invalid. For example, the body `{} {}` is invalid. ([RFC 8259, section 2][rfc8259-2])

## Response bodies

- <a id="body-0004"></a>**BODY-0004** A JSON response body uses the content type `application/json`. ([RFC 8259, section 11][rfc8259-11])

## Judgements

### <a id="body-0003"></a>BODY-0003 An unknown field is not valid

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC sets a rule for a lab interface. A JSON object can have any member name ([RFC 8259, section 4][rfc8259-4]).
- Reason: A client that sends a wrong field name receives an error, and the service does not ignore the value. The console APIs' OpenAPI documents also forbid properties that they do not name.

## Withdrawn

None.

[rfc8259-11]: https://www.rfc-editor.org/rfc/rfc8259#section-11
[rfc8259-2]: https://www.rfc-editor.org/rfc/rfc8259#section-2
[rfc8259-4]: https://www.rfc-editor.org/rfc/rfc8259#section-4
