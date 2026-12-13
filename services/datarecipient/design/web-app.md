# Mock data recipient: Web app

This area covers the brand's web app: its listener, pages and presentation, statements and policies. Other areas that cover the web app are [sign-up](sign-up.md), [sign-in](sign-in.md), [consent](consent.md), [authorisation](authorisation.md), [accounts and transactions](accounts-and-transactions.md) and the [consumer dashboard](consumer-dashboard.md).

## Scope of the web app

- <a id="dr-0200"></a>**DR-0200** The data recipient embeds and serves the web app as a React single-page application. The service is the backend for frontend of the web app. ([Judgement: web UIs as single-page applications that the service embeds (ADR 0014)][adr-0014])
- <a id="dr-0201"></a>**DR-0201** A hand-written OpenAPI document defines the web app API's contract. ([Judgement: API contracts in OpenAPI (ADR 0017)][adr-0017])
- <a id="dr-0202"></a>**DR-0202** The browser receives no token and no credential other than the session cookie. ([RFC 10017, section 7.1][rfc10017-cookie-session]; [the session cookie](sign-in.md#dr-0430))

## Listener

- <a id="dr-0203"></a>**DR-0203** The web app and its API are on the web app listener, with TLS, and the listener serves no other group of routes. ([Judgement: a web app listener on a data recipient (ADR 0025)][adr-0025])
- <a id="dr-0204"></a>**DR-0204** The web app listener's server certificate comes from the deployment's public CA. ([Judgement: a web app listener on a data recipient (ADR 0025)][adr-0025])
- <a id="dr-0205"></a>**DR-0205** The web app is always on, and no setting turns it off. ([Judgement: the web app is the product of the data recipient](#dr-0250))
- <a id="dr-0206"></a>**DR-0206** The setting `WEB_APP_ALLOWED_HOSTS` sets the web app's `Host` allowlist. It is required and has no default. ([a Host allowlist with no default](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0003))
- <a id="dr-0207"></a>**DR-0207** The setting `WEB_APP_BASE_URI` sets the web app's base URI, for example `https://localhost:8585`. It is required and has no default. The data recipient builds every email link from it, not from a request. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password])
- <a id="dr-0208"></a>**DR-0208** The web app follows the web UI library's rules for these items, except [the setting that turns a web UI on](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0002). ([Judgement: the web app is the product of the data recipient](#dr-0250))
  - [the `Host` allowlist](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0004)
  - [refusing cross-origin changes](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0005) and [no CORS headers](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0006)
  - [the security headers](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0007) and [the cache headers](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0008)
  - [the API under `/api/`](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0011), [404 for an unknown operation](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0012) and [the HTML page for every other path](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0013)
- <a id="dr-0209"></a>**DR-0209** Every API error response has a problem details body, and a refused form value produces a field error with a plain-language `detail`. ([a problem's field errors](../../../pkg/platform/problem/DESIGN.md#prob-0003); [a field error's detail](../../../pkg/platform/problem/DESIGN.md#prob-0005); [plain language in a consumer UI](../../../web/packages/ui/design/content.md#ui-0142))
- <a id="dr-0210"></a>**DR-0210** The API refuses a JSON request body that has an unknown field or a second JSON value. ([no unknown field](../../../pkg/platform/jsonhttp/DESIGN.md#body-0001); [one JSON value](../../../pkg/platform/jsonhttp/DESIGN.md#body-0002))
- <a id="dr-0211"></a>**DR-0211** The API refuses a request body larger than 16 KiB with 413. ([the problem for a body above the limit](../../../pkg/platform/problem/DESIGN.md#prob-0012); [Judgement: a request body of 16 KiB at most](#dr-0251))

## Pages

- <a id="dr-0212"></a>**DR-0212** These web app pages need no session. ([Judgement: a landing page that says what the app does](#dr-0252))
  - the landing page
  - the sign-up page, and the page that asks the consumer to check their email
  - the verification link page
  - the sign-in page
  - the password reset request page, and the password reset link page
  - the privacy policy and the CDR policy
- <a id="dr-0213"></a>**DR-0213** These web app pages need a session. ([every page with member data needs a session](sign-in.md#dr-0412))
  - the member details page
  - the home page
  - the bank selection page, the consent page and the redirection notice
  - the redirect URI page, and a page for each outcome of an authorisation flow
  - the account page
  - the consumer dashboard
  - the printable page of the records
- <a id="dr-0214"></a>**DR-0214** The landing page says in one sentence that the app shows the consumer's bank accounts in one place. It shows the brand's photo, a primary action to sign up and a link to sign in. ([Judgement: a landing page that says what the app does](#dr-0252))
- <a id="dr-0229"></a>**DR-0229** The sign-up page, the sign-in page and the password reset pages show the brand's access photo, when the brand has one. On a page 1280 CSS pixels wide, the photo sits next to the form, and on a narrow page a crop of the photo sits above the form. ([a brand's access photo](brand.md#dr-0127); [Judgement: a portrait photo of 4:5 next to a form](brand.md#dr-0154))
- <a id="dr-0215"></a>**DR-0215** The home page shows [the member's connections](accounts-and-transactions.md#dr-1101), or says that [the member has no connected bank](accounts-and-transactions.md#dr-1100). ([Judgement: a landing page that says what the app does](#dr-0252))

## Presentation

- <a id="dr-0216"></a>**DR-0216** The web app is mobile-first. Each page has a layout for a viewport 360 CSS pixels wide, designed first, and a layout for a viewport 1280 CSS pixels wide. ([Judgement: a mobile-first web app](#dr-0253))
- <a id="dr-0217"></a>**DR-0217** No page scrolls horizontally at a viewport 320 CSS pixels wide. ([WCAG 2.2, SC 1.4.10][wcag-1-4-10])
- <a id="dr-0218"></a>**DR-0218** Every page meets the consumer UI accessibility target. ([a consumer UI meets WCAG 2.2 Level AA](../../../web/packages/ui/design/accessibility.md#ui-0110))
- <a id="dr-0219"></a>**DR-0219** The web app uses the design system's components and tokens, with the brand's colours and fonts. ([Judgement: a design system on shadcn, Base UI and DTCG tokens (ADR 0016)][adr-0016])
- <a id="dr-0220"></a>**DR-0220** Every page has a header with the brand's logo, and the logo has the brand name as its text alternative. ([WCAG 2.2, SC 1.1.1][wcag-1-1-1])
- <a id="dr-0221"></a>**DR-0221** When the member is signed in, the header links to the home page, [the consumer dashboard](consumer-dashboard.md#dr-1155) and the member details page, and has a control to sign out. ([CDR Rules][cdr-rules], rule 1.14(1)(g); [Judgement: a landing page that says what the app does](#dr-0252); [Judgement: a page "Data sharing" with a link in the header of each page](consumer-dashboard.md#dr-1186))
- <a id="dr-0222"></a>**DR-0222** The web app's browser icon is the brand's mark. ([Judgement: a brand directory as the data holder has](brand.md#dr-0150))

## Statements and policies

- <a id="dr-0223"></a>**DR-0223** Every page has a footer with the password statement, the demonstration statement, and links to the privacy policy and the CDR policy. ([CDR Rules][cdr-rules], rule 7.2(8); [Judgement: the password statement on each page and in each email](#dr-0254))
- <a id="dr-0224"></a>**DR-0224** The password statement says that third parties do not need the consumer's password to get CDR data. For example: "Sorrel never needs your bank password. Never share your bank password with anyone". ([CDS: Common Authentication Standards][cds-cx-authentication]; [Judgement: the password statement on each page and in each email](#dr-0254))
- <a id="dr-0225"></a>**DR-0225** The demonstration statement says that the brand is a demonstration, not a real service, and that the consumer must provide only invented details. ([Judgement: a demonstration with invented details only](#dr-0255))
- <a id="dr-0226"></a>**DR-0226** The privacy policy and the CDR policy are separate pages, and the CDR policy is not part of the privacy policy. ([CDR Rules][cdr-rules], rule 7.2(2))
- <a id="dr-0227"></a>**DR-0227** The privacy policy states these items. ([Privacy Act 1988][privacy-act], APP 1.4)
  - the kinds of personal information that the brand collects and holds
  - how the brand collects and holds the personal information
  - why the brand collects, holds, uses and discloses the personal information
  - how a member accesses the personal information and asks for a correction
  - how a member makes a complaint, and how the brand handles it
  - whether the brand discloses personal information to recipients in other countries, and in which countries
- <a id="dr-1206"></a>**DR-1206** The setting `CDR_CONTACT_EMAIL` sets the brand's contact address. It is required and has no default. ([Judgement: settings with no lab default](deployment.md#dr-0650); [Judgement: one contact address for the alternative method of withdrawal and the requests for records](consumer-dashboard.md#dr-1190))
- <a id="dr-1207"></a>**DR-1207** The CDR policy says how the member withdraws a consent: with "Stop sharing" on the consumer dashboard, or by email to the contact address. It says that the brand gives effect to an email within 2 business days. ([CDR Rules][cdr-rules], rule 4.13(1) and (2); [Judgement: one contact address for the alternative method of withdrawal and the requests for records](consumer-dashboard.md#dr-1190))
- <a id="dr-1208"></a>**DR-1208** The CDR policy states the consequences of a withdrawal in the words of [the withdrawal dialog](consumer-dashboard.md#dr-1180). ([CDR Rules][cdr-rules], rule 7.2(4)(a); [Judgement: the withdrawal message in the words of the brand](consumer-dashboard.md#dr-1191))
- <a id="dr-0228"></a>**DR-0228** Each policy says at its start that the brand is a demonstration and that the policy is invented text. ([Judgement: a demonstration with invented details only](#dr-0255))

## Telemetry

The web app follows the Telemetry library's rules on [route patterns in place of raw paths](../../../pkg/platform/telemetry/DESIGN.md#tele-0005) and [no query string in a span](../../../pkg/platform/telemetry/DESIGN.md#tele-0007), and its telemetry never contains [the values that its telemetry requirement forbids](non-functional-requirements.md#dr-0002).

## Judgements

### <a id="dr-0250"></a>DR-0250 The web app is the product of the data recipient

- Kind: choice
- Basis: Step 3.3. The web UI library turns a web UI off by default, because a production service has no such UI ([the setting that turns a web UI on](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0002)).
- Reason: A data recipient has no function for a consumer without its app, so a setting that turns the app off serves no purpose. The library's other rules apply, because the browser risks are the same.

### <a id="dr-0251"></a>DR-0251 A request body of 16 KiB at most

- Kind: choice
- Basis: Step 3.2. The API's largest body is the member details, with fields of at most 200 characters ([the member details](sign-up.md#dr-0320)).
- Reason: 16 KiB is more than any valid body, even at 4 bytes per character. A smaller limit gives an attacker less memory to consume per request.

### <a id="dr-0252"></a>DR-0252 A landing page that says what the app does

- Kind: choice
- Basis: Step 3.3. The CDS sets no rule for a data recipient's pages before the consent.
- Reason: A consumer must know what the app does before they provide personal information. The home page has no function before a bank is connected, so it says so.

### <a id="dr-0253"></a>DR-0253 A mobile-first web app

- Kind: choice
- Basis: Step 3.3. Most consumer finance apps run on phones, and the design system tests a consumer UI at a viewport 360 CSS pixels wide.
- Reason: The lab has no native app, so the web app is the phone app. A desktop layout lets an engineer use the app beside the telemetry.

### <a id="dr-0254"></a>DR-0254 The password statement on each page and in each email

- Kind: choice
- Basis: Step 1. The CDS requires data recipients to make the statement "in consumer-facing interactions and communications" ([CDS: Common Authentication Standards][cds-cx-authentication]) but does not say which interactions.
- Reason: A statement in the footer of every page and email appears in every interaction, with no list to maintain. The data holder also shows it in the footer of every page of its online bank site ([the data holder's password statement](../../dataholder/design/online-bank-site.md#dh-1850)).

### <a id="dr-0255"></a>DR-0255 A demonstration with invented details only

- Kind: choice
- Basis: Step 3.1. The lab data has no value and is not protected like real personal information.
- Reason: A consumer who sees a realistic app might provide real details. The statement on every page and at the start of each policy tells them not to.

[adr-0014]: ../../../docs/adr/0014-web-uis-as-embedded-react-single-page-applications.md
[adr-0016]: ../../../docs/adr/0016-design-system-on-shadcn-base-ui-and-dtcg-tokens.md
[adr-0017]: ../../../docs/adr/0017-console-api-contracts-in-openapi.md
[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-cx-authentication]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_common-authentication-standards
[owasp-forgot-password]: https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html
[privacy-act]: https://www.legislation.gov.au/C2004A03712/latest/text
[rfc10017-cookie-session]: https://www.rfc-editor.org/rfc/rfc10017#section-7.1
[wcag-1-1-1]: https://www.w3.org/TR/WCAG22/#non-text-content
[wcag-1-4-10]: https://www.w3.org/TR/WCAG22/#reflow
