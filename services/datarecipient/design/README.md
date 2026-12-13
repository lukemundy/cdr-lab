# Mock data recipient

The mock data recipient is one accredited data recipient brand with a consumer web app. A consumer becomes a member of the brand, connects accounts at one or more data holders, and sees the CDR data of those accounts. Engineers use it as a test client for data holders, as a demonstration of the lab and as a reference implementation. Each instance has one brand, from a preset brand or a brand directory.

## Context

```mermaid
flowchart LR
  consumer["Consumer<br>[Person]"]
  recipient["Mock data recipient<br>[System]"]
  mail["Mail server<br>[External system]"]
  register["CDR Register<br>[External system]"]
  holder["Data holder<br>[External system]"]

  consumer -- "Signs up, signs in, gives and withdraws consent, sees the data and gets the records<br>HTTPS" --> recipient
  consumer -- "Authorises the sharing<br>HTTPS" --> holder
  recipient -- "Sends membership emails, CDR receipts and notifications<br>SMTP" --> mail
  recipient -- "Fetches SSAs, the banks and the accreditation number<br>HTTPS with mTLS" --> register
  recipient -- "Registers, fetches tokens, collects CDR data and revokes arrangements<br>HTTPS with mTLS" --> holder
  holder -- "Fetches the JWKS and notifies the recipient when an arrangement ends<br>HTTPS" --> recipient

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class consumer person
  class recipient system
  class mail,register,holder external
```

## Areas

| Area | File | Summary |
|---|---|---|
| Brand | [brand.md](brand.md) | The brand directory, the light and dark preset brands, and the name, logo and colours that the data recipient shows. |
| Web app | [web-app.md](web-app.md) | The web app's listener, pages and presentation, statements and policies. |
| Sign-up | [sign-up.md](sign-up.md) | Member sign-up, email address verification and member details. |
| Sign-in | [sign-in.md](sign-in.md) | Member sign-in, sign-out, session and password reset. |
| Participation | [participation.md](participation.md) | The software product, public listener, JWKS and sector identifier document, client certificate, Register, list of banks and registration with each bank. |
| Consent | [consent.md](consent.md) | Bank selection, the consent page, the redirection notice, the record of a consent, its withdrawal, the bank ending the collection, and expiry. |
| Authorisation | [authorisation.md](authorisation.md) | The authorisation flow at a bank, the callback, the tokens and the connection. |
| Data collection | [data-collection.md](data-collection.md) | The collection runs: the schedule, the calls, data storage, the record of each run and run failure. |
| Arrangement revocation | [arrangement-revocation.md](arrangement-revocation.md) | The CDR Arrangement Revocation endpoint: a bank's notice, its authentication and the arrangement checks. |
| Accounts and transactions | [accounts-and-transactions.md](accounts-and-transactions.md) | Connections, accounts, balances and transactions in the web app. |
| Consumer dashboard | [consumer-dashboard.md](consumer-dashboard.md) | The page that lists a member's consents, current and ended, and lets the member withdraw a consent. |
| Copy of the records | [copy-of-the-records.md](copy-of-the-records.md) | A member's copy of the consent records, as a JSON file and a printable page, from the dashboard. |
| Notifications | [notifications.md](notifications.md) | CDR receipts, the collection expiry notification and 90-day notifications: their content, sending and records. |
| Email | [email.md](email.md) | Emails to a member: their content and presentation. |
| Deployment | [deployment.md](deployment.md) | The preset brands in the lab, ports, Register records, deployment from the umbrella chart, and CI. |
| Non-functional requirements | [non-functional-requirements.md](non-functional-requirements.md) | Telemetry, secrets, restart, portability and health. |

## Library specifications

| Library | Specification |
|---|---|
| `pkg/authserver` | [Authorisation server library](../../../pkg/authserver/design/README.md) |
| `pkg/cdrclient` | [CDR client library](../../../pkg/cdrclient/DESIGN.md) |
| `pkg/cds` | [CDS HTTP library](../../../pkg/cds/DESIGN.md) |
| `pkg/eventsourcing` | None. |
| `pkg/platform/asset` | [Fixed file library](../../../pkg/platform/asset/DESIGN.md) |
| `pkg/platform/branddir` | [Brand directory library](../../../pkg/platform/branddir/DESIGN.md) |
| `pkg/platform/consolehttp` | [Web UI library](../../../pkg/platform/consolehttp/DESIGN.md) |
| `pkg/platform/database` | [Database library](../../../pkg/platform/database/DESIGN.md) |
| `pkg/platform/email` | [Email library](../../../pkg/platform/email/DESIGN.md) |
| `pkg/platform/httproute` | None. |
| `pkg/platform/httpserver` | [HTTP server library](../../../pkg/platform/httpserver/DESIGN.md) |
| `pkg/platform/jobs` | None. |
| `pkg/platform/jsonhttp` | [JSON body library](../../../pkg/platform/jsonhttp/DESIGN.md) |
| `pkg/platform/lifecycle` | None. |
| `pkg/platform/problem` | [Problem details library](../../../pkg/platform/problem/DESIGN.md) |
| `pkg/platform/telemetry` | [Telemetry library](../../../pkg/platform/telemetry/DESIGN.md) |
| `pkg/platform/websession` | [Web session library](../../../pkg/platform/websession/DESIGN.md) |

## Goals

- One data recipient brand per instance, from a brand directory that the configuration selects or from a preset brand ([brand](brand.md)).
- For consumers: a mobile-first web app with a landing page, sign-up, email address verification, member details, sign-in, sign-out and password reset ([web app](web-app.md), [sign-up](sign-up.md), [sign-in](sign-in.md)).
- Membership emails, sent through the deployment's mail server ([email](email.md)).
- By email: a CDR receipt after each consent and withdrawal, a collection expiry notification after a notice from a bank, and a 90-day notification for each current consent ([notifications](notifications.md)).
- The brand's participation in the CDR: a software product on the Register, a JWKS, a client certificate, the list of banks and a registration with each bank, through the [CDR client library](../../../pkg/cdrclient/DESIGN.md) ([participation](participation.md)).
- A connection to a bank: a collection consent and a use consent that carry the information that the CDR Rules require, and an authorisation at the bank with PAR, PKCE and JARM ([consent](consent.md), [authorisation](authorisation.md)).
- Collection of the accounts, balances and transactions after the connection, daily and whenever the member asks, with a record of each consent and collection run ([data collection](data-collection.md)).
- Connections, accounts, balances and transactions in the web app ([accounts and transactions](accounts-and-transactions.md)).
- A consumer dashboard that lists the member's consents and lets the member withdraw one, which ends the arrangement at the bank ([consumer dashboard](consumer-dashboard.md), [consent](consent.md)).
- A copy of the records of each of the member's consents, available from the dashboard at once, even after the collected data is deleted ([copy of the records](copy-of-the-records.md)).
- The CDR Arrangement Revocation endpoint for bank notices, ending the collection at a notice, ending each consent at its expiry, and deleting the redundant data when the use consent ends ([arrangement revocation](arrangement-revocation.md), [consent](consent.md)).
- Two preset brands, the light `sorrel` and the dark `basalt`, running in the lab at the same time, and deployment of the brands from the umbrella chart ([brand](brand.md), [deployment](deployment.md)).
- Conformance suite tests of the data recipient as a participant: its JWKS, one connection to the default bank and its withdrawal, and its CDR Arrangement Revocation endpoint ([conformance suite](../../../conformance/DESIGN.md)).

## Non-goals

- Multi-factor authentication and passkeys. The password is the only factor ([sign-in](sign-in.md)).
- Identity checks of a member, for example with the Document Verification Service. The data recipient checks only the format of the member details ([sign-up](sign-up.md)).
- Changing a member's email address, or changing the password with the current password. A member changes the password with a password reset ([sign-in](sign-in.md)).
- Removing a member.
- An operator interface and an operator console. Engineers use telemetry ([non-functional requirements](non-functional-requirements.md)).
- A native mobile app.
- A record of complaints. The CDR policy gives a contact address for complaints, and nobody acts on an email to it in the lab ([production gaps](../../../docs/production-gaps.md)).
- CDR receipts or notifications by SMS or push notification. Each goes by email ([notifications](notifications.md)).
- Amending a consent. The data holder does not support amending an authorisation ([data holder non-goals](../../dataholder/design/README.md#non-goals)).
- An election to delete redundant data, and de-identification. Every brand deletes all redundant data ([no election to delete](consent.md#dr-0853)).
- Direct marketing consents, de-identification consents and disclosure consents.
- A bank's detailed account data and customer data. The consent asks only for the data that the web app shows ([the data clusters](consent.md#dr-0851)).

## Withdrawn

- <a id="dr-0015"></a>**DR-0015** Removed.
- <a id="dr-0016"></a>**DR-0016** Removed.
- <a id="dr-0051"></a>**DR-0051** Removed.
- <a id="dr-0052"></a>**DR-0052** Removed.
- <a id="dr-0420"></a>**DR-0420** Moved to [the sessions on the server](../../../pkg/platform/websession/DESIGN.md#sess-0001).
- <a id="dr-0421"></a>**DR-0421** Moved to [the entropy of a session ID](../../../pkg/platform/websession/DESIGN.md#sess-0002).
- <a id="dr-0424"></a>**DR-0424** Moved to [more than one session for a subject](../../../pkg/platform/websession/DESIGN.md#sess-0004).
- <a id="dr-0427"></a>**DR-0427** Moved to [no access after the end of a session](../../../pkg/platform/websession/DESIGN.md#sess-0007).
- <a id="dr-0428"></a>**DR-0428** Moved to [the free place of the request](../../../pkg/platform/websession/DESIGN.md#sess-0006).
- <a id="dr-0432"></a>**DR-0432** Moved to [no `Domain`, no `Max-Age` and no `Expires`](../../../pkg/platform/websession/DESIGN.md#sess-0010).
- <a id="dr-0626"></a>**DR-0626** Moved to [the connection test of the conformance suite](../../../conformance/DESIGN.md#conf-0065).
- <a id="dr-0751"></a>**DR-0751** Removed.
- <a id="dr-0838"></a>**DR-0838** Removed.
- <a id="dr-0854"></a>**DR-0854** Removed.
- <a id="dr-0857"></a>**DR-0857** Removed.
