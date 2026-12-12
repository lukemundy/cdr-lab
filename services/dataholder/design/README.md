# Mock data holder

The mock data holder is one CDR data holder brand in the banking sector, as the CDS specifies it. Data recipients and public clients in the lab use it as they would use a production data holder, and a real component switches from the mock to a production data holder by changing only its configuration ([portability](non-functional-requirements.md#dh-0013)). Each instance has one brand, from a preset brand or a brand directory. The lab-only operator interface, operator console and online bank site add test functions that production does not have.

## Context

```mermaid
flowchart LR
  consumer["Consumer<br>[Person]"]
  operator["Lab operator<br>[Person]"]
  public["Public client<br>[External system]"]
  recipient["Data recipient software product<br>[External system]"]
  dataholder["Mock data holder<br>[System]"]
  register["Mock CDR Register<br>[External system]"]
  mail["Mail server<br>[External system]"]

  public -- "Gets product reference data and status<br>HTTPS" --> dataholder
  recipient -- "Registers, gets tokens and gets CDR data<br>HTTPS, mTLS" --> dataholder
  consumer -- "Authenticates and authorises<br>HTTPS" --> dataholder
  consumer -- "Uses the online bank site (lab-only)<br>HTTPS" --> dataholder
  operator -- "Creates customer data and manages the lab<br>HTTP" --> dataholder
  dataholder -- "Gets the JWKS and software product statuses<br>HTTPS" --> register
  dataholder -- "Notifies the recipient when an arrangement ends<br>HTTPS" --> recipient
  dataholder -- "Sends the OTP email<br>SMTP" --> mail

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class consumer,operator person
  class dataholder system
  class public,recipient,register,mail external
```

## Areas

| Area | File | Summary |
|---|---|---|
| Brand | [brand.md](brand.md) | The brand directory, the preset brands, and the name, logo and colours the data holder displays. |
| Product reference data | [product-reference-data.md](product-reference-data.md) | The brand's products and how they load, plus Get Products, Get Product Detail, Get Status and Get Outages. |
| API standards | [api-standards.md](api-standards.md) | Endpoints, versions, headers, errors, CORS and transport security for all CDR APIs. |
| Authorisation server | [authorisation-server.md](authorisation-server.md) | The data holder's authorisation server choices, the authorisation request and the tokens for an arrangement. |
| Registration | [registration.md](registration.md) | Registering a software product with an SSA, and validating the request. |
| Registration management | [registration-management.md](registration-management.md) | Registration management, the participant statuses from the Register and how the data holder reacts to them. |
| Consumer authentication | [consumer-authentication.md](consumer-authentication.md) | Authenticating a consumer with a one-time password, and the OTP email. |
| Authorisation | [authorisation.md](authorisation.md) | The authorisation page, the authorisation response, the CDR arrangement and how the consumer pages look. |
| End of an arrangement | [end-of-an-arrangement.md](end-of-an-arrangement.md) | CDR arrangement revocation, withdrawal, the end of the sharing period and of eligibility, and notifying the data recipient. |
| Banking APIs | [banking-apis.md](banking-apis.md) | Customers and accounts, the APIs that return an arrangement's CDR data, and the record of disclosures. |
| Operator interface | [operator-interface.md](operator-interface.md) | The lab-only HTTP API that creates customer data, loads customer sets, closes accounts and withdraws authorisations. |
| Operator console | [operator-console.md](operator-console.md) | The lab-only browser UI for the lab operator. |
| Operator console actions and create forms | [operator-console-create.md](operator-console-create.md) | The operator console's actions and create forms. |
| Operator console API | [operator-console-api.md](operator-console-api.md) | The operator console's API. |
| Online bank site | [online-bank-site.md](online-bank-site.md) | The lab-only online bank site's pages and how they look. |
| Online bank site sign-in | [online-bank-site-sign-in.md](online-bank-site-sign-in.md) | Sign-up, sign-in, sign-out and sessions on the online bank site. |
| Online bank site accounts | [online-bank-site-accounts.md](online-bank-site-accounts.md) | Accounts on the online bank site, and opening and closing an account. |
| Consumer dashboard | [consumer-dashboard.md](consumer-dashboard.md) | The consumer dashboard, where a consumer views and withdraws each authorisation. |
| Online bank site API | [online-bank-site-api.md](online-bank-site-api.md) | The online bank site's API. |
| Deployment | [deployment.md](deployment.md) | The four preset brands in the lab, and publishing the image and the Helm chart. |
| Non-functional requirements | [non-functional-requirements.md](non-functional-requirements.md) | Performance, restart, telemetry, secrets, least privilege, portability, conformance, local run and health. |

## Library specifications

| Library | Specification |
|---|---|
| `pkg/authserver` | [Authorisation server library](../../../pkg/authserver/design/README.md) |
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
| `pkg/platform/operatorhttp` | [Operator interface library](../../../pkg/platform/operatorhttp/DESIGN.md) |
| `pkg/platform/problem` | [Problem details library](../../../pkg/platform/problem/DESIGN.md) |
| `pkg/platform/telemetry` | [Telemetry library](../../../pkg/platform/telemetry/DESIGN.md) |
| `pkg/platform/websession` | [Web session library](../../../pkg/platform/websession/DESIGN.md) |

## Goals

- One data holder brand in the banking sector for each instance. The brand comes from a brand directory that the configuration selects, or from a preset brand. It supplies the name, logo and colours for the consumer pages, the OTP email and the operator console shell, and it supplies the product catalogue ([brand](brand.md)).
- For public clients: Get Products, Get Product Detail, Get Status and Get Outages on the public listener ([product reference data](product-reference-data.md)).
- For data recipient software products:
  - the brand's OpenID Provider configuration and JWKS ([authorisation server](authorisation-server.md))
  - registration with an SSA, and registration management ([registration](registration.md), [registration management](registration-management.md))
  - the token endpoint, for the client credentials, authorisation code and refresh token grants, and the PAR, authorisation, introspection, token revocation and CDR arrangement revocation endpoints ([authorisation server](authorisation-server.md))
  - Get Customer, Get Accounts, Get Account Detail, Get Account Balance, Get Bulk Balances, Get Balances For Specific Accounts, Get Transactions For Account, Get Transaction Detail and UserInfo ([banking APIs](banking-apis.md))
- For consumers: authentication with a one-time password, and the authorisation page in a browser ([consumer authentication](consumer-authentication.md), [authorisation](authorisation.md)).
- Ending an arrangement: revocation by the data recipient, withdrawal by the consumer, the end of the sharing period and the end of the consumer's eligibility, with a notice to the data recipient ([end of an arrangement](end-of-an-arrangement.md)).
- Reacting to a software product's participant status on the Register ([registration management](registration-management.md)).
- The brand's customers, accounts and transactions ([banking APIs](banking-apis.md)).
- For the lab operator (lab-only):
  - the operator interface, which creates customer data, loads a set of customers, closes accounts and withdraws authorisations for a consumer ([operator interface](operator-interface.md))
  - the operator console ([operator console](operator-console.md))
  - loading product reference data ([product reference data](product-reference-data.md))
- For consumers (lab-only): the brand's online bank site. It has a landing page, the current products, sign-up, sign-in and sign-out, accounts with their balances and transactions, opening and closing an account, and the consumer dashboard ([online bank site](online-bank-site.md)).
- The four preset brands in the lab at the same time, each as its own instance, behind a lab-only compose profile ([deployment](deployment.md)).
- CI publishes the data holder image and a Helm chart from `main`. An operator then deploys a brand to Kubernetes by changing only configuration ([deployment](deployment.md)).

## Non-goals

- The other banking APIs: payees, direct debits, scheduled payments and instalment plans. Get Customer Detail is also out of scope ([banking APIs](banking-apis.md)).
- Amending an authorisation ([authorisation](authorisation.md)).
- Customers that are organisations, joint accounts, secondary users and nominated representatives ([banking APIs](banking-apis.md)).
- Redirect to App and decoupled authentication. The data holder has no app ([consumer authentication](consumer-authentication.md)).
- Changing the data holder's signing key.
- Encryption of ID tokens and of authorisation responses ([no encryption of ID tokens or authorisation responses](../../../pkg/authserver/design/configuration.md#auth-0017)).
- The admin APIs: Get Metrics and Metadata Update.
- The CDS traffic thresholds, and the 429 response for a request above them ([no throttle at the traffic thresholds](non-functional-requirements.md#dh-0021)).
- A CDR policy for the data holder. Rule 7.2(8) requires each online service of the data holder, including the online bank site, to make it readily available ([online bank site](online-bank-site.md)).
- Real authentication of a consumer on the online bank site. The site checks no password ([online bank site sign-in](online-bank-site-sign-in.md)).
- Any email from the data holder to the consumer other than the OTP email. At the end of an arrangement, for example, the data holder notifies the data recipient and sends the consumer no email ([end of an arrangement](end-of-an-arrangement.md)).
- The brand in the operator console's content. Only the shell and the link and primary action colours show the brand ([operator console](operator-console.md)).
- Running the conformance suite or the OpenID conformance suite in CI against any preset brand except the default one ([deployment](deployment.md)).
- Changing the brand of a running instance. A change needs a restart ([brand](brand.md)).
- Other industries.
- Deprecated endpoint versions. The data holder serves only the current version of each endpoint ([API standards](api-standards.md)).
- Letting the lab operator change the outcome of Get Status and Get Outages ([product reference data](product-reference-data.md)).
- The mock CDR PKI. It is a separate component ([PKI specification](../../../pki/DESIGN.md)).

## Withdrawn

- <a id="dh-0001"></a>**DH-0001** Removed.
- <a id="dh-0020"></a>**DH-0020** Removed.
- <a id="dh-0232"></a>**DH-0232** Removed.
- <a id="dh-0323"></a>**DH-0323** Moved to [the tokens of a brand directory](../../../pkg/platform/branddir/DESIGN.md#brand-0001).
- <a id="dh-0324"></a>**DH-0324** Moved to [the logo of a brand directory](../../../pkg/platform/branddir/DESIGN.md#brand-0002).
- <a id="dh-0325"></a>**DH-0325** Moved to [the PNG logo for an email](../../../pkg/platform/branddir/DESIGN.md#brand-0003).
- <a id="dh-0326"></a>**DH-0326** Moved to [the mark of a brand directory](../../../pkg/platform/branddir/DESIGN.md#brand-0004).
- <a id="dh-0330"></a>**DH-0330** Moved to [the attribution file of the photos](../../../pkg/platform/branddir/DESIGN.md#brand-0005).
- <a id="dh-0332"></a>**DH-0332** Moved to [the length of the `brandName`](../../../pkg/platform/branddir/DESIGN.md#brand-0006).
- <a id="dh-0333"></a>**DH-0333** Moved to [no control character in the `brandName`](../../../pkg/platform/branddir/DESIGN.md#brand-0007).
- <a id="dh-0336"></a>**DH-0336** Moved to [each token of a brand of the design system](../../../pkg/platform/branddir/DESIGN.md#brand-0008).
- <a id="dh-0338"></a>**DH-0338** Moved to [no unknown field and no unknown file](../../../pkg/platform/branddir/DESIGN.md#brand-0009).
- <a id="dh-0339"></a>**DH-0339** Moved to [no format version](../../../pkg/platform/branddir/DESIGN.md#brand-0010).
- <a id="dh-0340"></a>**DH-0340** Moved to [no entry whose name starts with `..`](../../../pkg/platform/branddir/DESIGN.md#brand-0011).
- <a id="dh-0341"></a>**DH-0341** Moved to [fonts from the fixed set](../../../pkg/platform/branddir/DESIGN.md#brand-0012).
- <a id="dh-0342"></a>**DH-0342** Moved to [colours in the sRGB gamut](../../../pkg/platform/branddir/DESIGN.md#brand-0013).
- <a id="dh-0345"></a>**DH-0345** Moved to [the SVG files](../../../pkg/platform/branddir/DESIGN.md#brand-0014).
- <a id="dh-0347"></a>**DH-0347** Moved to [a square mark](../../../pkg/platform/branddir/DESIGN.md#brand-0015).
- <a id="dh-0348"></a>**DH-0348** Moved to [the size of `logo.png`](../../../pkg/platform/branddir/DESIGN.md#brand-0016).
- <a id="dh-0349"></a>**DH-0349** Moved to [the aspect ratio of `logo.png`](../../../pkg/platform/branddir/DESIGN.md#brand-0017).
- <a id="dh-0350"></a>**DH-0350** Moved to [the size of each JSON file](../../../pkg/platform/branddir/DESIGN.md#brand-0018).
- <a id="dh-0351"></a>**DH-0351** Moved to [a photo that is a WebP image and not animated](../../../pkg/platform/branddir/DESIGN.md#brand-0019).
- <a id="dh-0354"></a>**DH-0354** Moved to [the size of an image from its header](../../../pkg/platform/branddir/DESIGN.md#brand-0020).
- <a id="dh-0357"></a>**DH-0357** Moved to [the size of the brand directory](../../../pkg/platform/branddir/DESIGN.md#brand-0021).
- <a id="dh-0359"></a>**DH-0359** Moved to [one error that names each file and rule](../../../pkg/platform/branddir/DESIGN.md#brand-0022).
- <a id="dh-0376"></a>**DH-0376** Moved to [SVG files in the SVG namespace, and a square mark](../../../pkg/platform/branddir/DESIGN.md#brand-0030).
- <a id="dh-0377"></a>**DH-0377** Moved to [a `logo.png` 96 pixels high and at most 768 pixels wide](../../../pkg/platform/branddir/DESIGN.md#brand-0031).
- <a id="dh-0497"></a>**DH-0497** Removed.
- <a id="dh-0637"></a>**DH-0637** Removed.
- <a id="dh-0678"></a>**DH-0678** Removed.
- <a id="dh-0707"></a>**DH-0707** Removed.
- <a id="dh-0848"></a>**DH-0848** Moved to [no script in an SVG file of the brand](../../../pkg/platform/branddir/DESIGN.md#brand-0024).
- <a id="dh-0854"></a>**DH-0854** Removed.
- <a id="dh-0863"></a>**DH-0863** Moved to [no script in an SVG file of the brand](../../../pkg/platform/branddir/DESIGN.md#brand-0032).
- <a id="dh-1244"></a>**DH-1244** Moved to [the sender name of an email](../../../pkg/platform/email/DESIGN.md#mail-0001).
- <a id="dh-1245"></a>**DH-1245** Moved to [one valid `From` header](../../../pkg/platform/email/DESIGN.md#mail-0002).
- <a id="dh-1246"></a>**DH-1246** Moved to [no display name in `MAIL_FROM`](../../../pkg/platform/email/DESIGN.md#mail-0003).
- <a id="dh-1248"></a>**DH-1248** Moved to [the logo in a `multipart/related` body](../../../pkg/platform/email/DESIGN.md#mail-0005).
- <a id="dh-1249"></a>**DH-1249** Moved to [no line longer than 998 characters](../../../pkg/platform/email/DESIGN.md#mail-0006).
- <a id="dh-1250"></a>**DH-1250** Moved to [the transfer encoding `quoted-printable`](../../../pkg/platform/email/DESIGN.md#mail-0007).
- <a id="dh-1281"></a>**DH-1281** Moved to [the brand name as the sender name](../../../pkg/platform/email/DESIGN.md#mail-0020).
- <a id="dh-1448"></a>**DH-1448** Moved to [the `detail` of a refusal in the dialog or the form of the action](../../../web/packages/web-platform/DESIGN.md#wcon-0014).
- <a id="dh-1449"></a>**DH-1449** Moved to [the current state after each action](../../../web/packages/web-platform/DESIGN.md#wcon-0015).
- <a id="dh-1450"></a>**DH-1450** Moved to [the UI never sends an action again by itself](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0301).
- <a id="dh-1451"></a>**DH-1451** Moved to [the result of a success in a toast](../../../web/packages/web-platform/DESIGN.md#wcon-0016).
- <a id="dh-1473"></a>**DH-1473** Moved to [the filter, the search, the sort and the page of a list are in the URL](../../../web/packages/web-platform/DESIGN.md#wcon-0001).
- <a id="dh-1480"></a>**DH-1480** Removed.
- <a id="dh-1862"></a>**DH-1862** Removed.
- <a id="dh-2033"></a>**DH-2033** Moved to [the sessions on the server](../../../pkg/platform/websession/DESIGN.md#sess-0001).
- <a id="dh-2035"></a>**DH-2035** Moved to [the entropy of a session ID](../../../pkg/platform/websession/DESIGN.md#sess-0002).
- <a id="dh-2037"></a>**DH-2037** Moved to [the end of the session of the request](../../../pkg/platform/websession/DESIGN.md#sess-0003).
- <a id="dh-2040"></a>**DH-2040** Moved to [more than one session for a subject](../../../pkg/platform/websession/DESIGN.md#sess-0004).
- <a id="dh-2043"></a>**DH-2043** Moved to [the free place of the request](../../../pkg/platform/websession/DESIGN.md#sess-0006).
- <a id="dh-2044"></a>**DH-2044** Moved to [no access after the end of a session](../../../pkg/platform/websession/DESIGN.md#sess-0007).
- <a id="dh-2048"></a>**DH-2048** Moved to [no `Domain`, no `Max-Age` and no `Expires`](../../../pkg/platform/websession/DESIGN.md#sess-0010).
- <a id="dh-2049"></a>**DH-2049** Moved to [the expiry of the session cookie](../../../pkg/platform/websession/DESIGN.md#sess-0011).
- <a id="dh-2091"></a>**DH-2091** Moved to [the selector of the stylesheet of the brand](../../../pkg/platform/branddir/DESIGN.md#brand-0023).
