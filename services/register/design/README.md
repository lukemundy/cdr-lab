# Mock CDR Register

The mock CDR Register is the CDR Register as the CDS specifies it. Data holders, data recipients and public clients in the lab use it as they use the production Register that the ACCC operates. A real component switches from the mock Register to the production Register by changing only its configuration ([portability](non-functional-requirements.md#reg-0005)). In a running lab, the Register is also the mock CDR intermediate CA ([ADR 0022][adr-0022]). The lab-only operator interface, operator console and participant load provide test functions that the production Register lacks.

## Context

```mermaid
flowchart LR
  operator["Lab operator<br>[Person]"]
  public["Public client<br>[External system]"]
  recipient["Data recipient software product<br>[External system]"]
  dataholder["Data holder brand<br>[External system]"]
  register["Mock CDR Register<br>[System]"]

  public -- "Gets the data holder brands summary<br>HTTPS" --> register
  recipient -- "Gets tokens, SSAs and the data holder brands<br>HTTPS, mTLS" --> register
  recipient -- "Gets the data holder statuses<br>HTTPS" --> register
  dataholder -- "Gets the JWKS, the data recipients and the participant statuses<br>HTTPS" --> register
  dataholder -- "Gets the CRL<br>HTTP" --> register
  operator -- "Manages participants and CDR certificates<br>HTTP" --> register
  register -- "Gets the software product's JWKS<br>HTTPS" --> recipient

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class operator person
  class register system
  class public,recipient,dataholder external
```

## Areas

| Area | File | Summary |
|---|---|---|
| Participants | [participants.md](participants.md) | The participant model, the participant statuses and the cascades of a status change. |
| Register APIs | [register-apis.md](register-apis.md) | The endpoints, versions, headers, errors, caching, pagination, CORS and transport security of the Register APIs. |
| Software statement assertion | [software-statement-assertion.md](software-statement-assertion.md) | Get SSA, the claims and the signature of an SSA, and Get JWKS. |
| Authorisation server | [authorisation-server.md](authorisation-server.md) | The Register's choices for its authorisation server, the token endpoint and the signing keys. |
| Certificate management | [certificate-management.md](certificate-management.md) | Issuing CDR client and server certificates from a CSR, and the CDR CA bundle. |
| Certificate revocation | [certificate-revocation.md](certificate-revocation.md) | Revoking a CDR certificate, the CRL, and the revocation check of client certificates. |
| Operator interface | [operator-interface.md](operator-interface.md) | The lab-only HTTP API that creates and changes participants and changes their statuses. |
| Operator console | [operator-console.md](operator-console.md) | The lab-only browser UI for the lab operator: its views, the history, the presentation and the listener. |
| Operator console actions | [operator-console-actions.md](operator-console-actions.md) | The actions of the operator console, including the actions on CDR certificates. |
| Operator console forms | [operator-console-forms.md](operator-console-forms.md) | The create, add and change forms of the operator console. |
| Operator console API | [operator-console-api.md](operator-console-api.md) | The console API for reads, the history, the key sets and the status actions. |
| Operator console change API | [operator-console-change-api.md](operator-console-change-api.md) | The console API for creating, adding and changing records, and for CDR certificates. |
| Deployment | [deployment.md](deployment.md) | The participant load, the Helm chart's seed, the example seed of the four preset brands, and the publication of the image and the chart. |
| Non-functional requirements | [non-functional-requirements.md](non-functional-requirements.md) | Propagation, restart, telemetry, secrets, portability, conformance, local run and health. |

## Library specifications

| Library | Specification |
|---|---|
| `pkg/authserver` | [Authorisation server library](../../../pkg/authserver/design/README.md) |
| `pkg/ca` | [CA library](../../../pkg/ca/DESIGN.md) |
| `pkg/cds` | [CDS HTTP library](../../../pkg/cds/DESIGN.md) |
| `pkg/eventsourcing` | None. |
| `pkg/platform/consolehttp` | [Web UI library](../../../pkg/platform/consolehttp/DESIGN.md) |
| `pkg/platform/database` | [Database library](../../../pkg/platform/database/DESIGN.md) |
| `pkg/platform/httproute` | None. |
| `pkg/platform/httpserver` | [HTTP server library](../../../pkg/platform/httpserver/DESIGN.md) |
| `pkg/platform/jobs` | None. |
| `pkg/platform/jsonhttp` | [JSON body library](../../../pkg/platform/jsonhttp/DESIGN.md) |
| `pkg/platform/lifecycle` | None. |
| `pkg/platform/operatorhttp` | [Operator interface library](../../../pkg/platform/operatorhttp/DESIGN.md) |
| `pkg/platform/problem` | [Problem details library](../../../pkg/platform/problem/DESIGN.md) |
| `pkg/platform/telemetry` | [Telemetry library](../../../pkg/platform/telemetry/DESIGN.md) |

## Goals

- The CDR participants: data holder legal entities and brands, data recipient legal entities and brands, and software products, with their statuses and the cascades of a status change ([participants](participants.md)).
- For public clients and participants: the public Register APIs on TLS, and the secure Register APIs on mTLS ([Register APIs](register-apis.md)).
- For data recipient software products:
  - the Register authorisation server: the OpenID Provider configuration, the token endpoint and the access token signing keys ([authorisation server](authorisation-server.md))
  - Get SSA, with each SSA signed with a key that Get JWKS publishes ([software statement assertion](software-statement-assertion.md))
- For the lab operator (lab-only), the Register as the mock CDR intermediate CA ([ADR 0022][adr-0022]):
  - issuing CDR client and server certificates from a CSR, and the CDR CA bundle ([certificate management](certificate-management.md))
  - revoking CDR certificates, and the CRL that the Register signs and serves ([certificate revocation](certificate-revocation.md))
- The revocation check of client certificates against the Register's own CRL ([certificate revocation](certificate-revocation.md)).
- For the lab operator (lab-only):
  - the operator interface, which creates, loads and changes participants, registers client certificates and changes statuses ([operator interface](operator-interface.md))
  - the operator console ([operator console](operator-console.md))
  - loading a full set of participant data from a file ([deployment](deployment.md))
- The Helm chart's load of a participant seed file, and an example seed file of the data holder's four preset brands ([deployment](deployment.md)).
- CI publication of the Register image and a Helm chart from `main`, so that an operator can deploy the Register to Kubernetes with configuration only ([deployment](deployment.md)).

## Non-goals

- Register calls to data holders: Get Metrics and Metadata Update. The ACCC has not implemented the Metadata Update trigger ([standards-maintenance #537][dsb-537]).
- Deprecated endpoint versions. The Register serves only the current version of each endpoint ([Register APIs](register-apis.md)).
- The Participant Portal, the accreditation workflow and the processes of the CDR Rules.
- The automatic archive of dormant entries ([CDS: Archiving][cds-archiving]).
- The set-up of the mock CDR PKI: the CAs, and the certificates of the lab services and tests. It is a separate component ([PKI specification](../../../pki/DESIGN.md)). The [CA library](../../../pkg/ca/DESIGN.md) defines the profiles of the certificates that the Register issues.

## Withdrawn

- <a id="reg-0002"></a>**REG-0002** Removed.
- <a id="reg-0021"></a>**REG-0021** Removed.
- <a id="reg-0715"></a>**REG-0715** Removed.
- <a id="reg-1052"></a>**REG-1052** Moved to [the filter, the search, the sort and the page of a list are in the URL](../../../web/packages/web-platform/DESIGN.md#wcon-0001).
- <a id="reg-1061"></a>**REG-1061** Removed.
- <a id="reg-1089"></a>**REG-1089** Moved to [Judgement: the state of a list is in the URL](../../../web/packages/web-platform/DESIGN.md#wcon-0020).
- <a id="reg-1220"></a>**REG-1220** Moved to [the `detail` of a refusal in the dialog or the form of the action](../../../web/packages/web-platform/DESIGN.md#wcon-0014).
- <a id="reg-1222"></a>**REG-1222** Moved to [the current state after each action](../../../web/packages/web-platform/DESIGN.md#wcon-0015).
- <a id="reg-1223"></a>**REG-1223** Moved to [the UI never sends an action again by itself](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0301).
- <a id="reg-1224"></a>**REG-1224** Moved to [the result of a success in a toast](../../../web/packages/web-platform/DESIGN.md#wcon-0016).
- <a id="reg-1283"></a>**REG-1283** Moved to [Judgement: each view gets the current state after a refusal](../../../web/packages/web-platform/DESIGN.md#wcon-0026).
- <a id="reg-1430"></a>**REG-1430** Moved to [the removal of the white space at the ends of each value](../../../web/packages/web-platform/DESIGN.md#wcon-0008).
- <a id="reg-1431"></a>**REG-1431** Moved to [the lines of a list with no white space and no empty lines](../../../web/packages/web-platform/DESIGN.md#wcon-0009).
- <a id="reg-1444"></a>**REG-1444** Moved to [the UI never sends an action again by itself](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0301).
- <a id="reg-1489"></a>**REG-1489** Moved to [Judgement: the UI removes the white space at the ends of each value](../../../web/packages/web-platform/DESIGN.md#wcon-0023).

[adr-0022]: ../../../docs/adr/0022-run-the-mock-cdr-intermediate-ca-in-the-register.md
[dsb-537]: https://github.com/ConsumerDataStandardsAustralia/standards-maintenance/issues/537
[cds-archiving]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#archiving
