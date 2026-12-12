# Mock data holder: Online bank site sign-in

This area specifies sign-up, sign-in, sign-out and sessions on the online bank site, how the site stays separate from consumer authentication, and the site's listener.

## Sign-up

- <a id="dh-2000"></a>**DH-2000** The sign-up page asks only for the first name, last name and email address. The first name is optional. ([Judgement: the sign-up is a create of a customer of the operator](#dh-2100))
- <a id="dh-2001"></a>**DH-2001** The sign-up page asks for no password or identity document, and the data holder checks no identity at sign-up. ([Judgement: the sign-up is a create of a customer of the operator](#dh-2100))
- <a id="dh-2002"></a>**DH-2002** A sign-up creates the customer under the rules for [creating a customer in the operator interface](operator-interface.md#dh-0720), for each value. [The `lastName` rule](operator-interface.md#dh-0734) applies, for example. ([Judgement: the sign-up is a create of a customer of the operator](#dh-2100))
- <a id="dh-2003"></a>**DH-2003** A sign-up assigns the new customer a customer number under the customer number rules. ([the customer number](consumer-authentication.md#dh-1201); [Judgement: the sign-up is a create of a customer of the operator](#dh-2100))
- <a id="dh-2004"></a>**DH-2004** The operator interface and the operator console show a customer who signed up in the same way as a customer that the operator created. The data holder records no sign-up channel. ([Judgement: the sign-up is a create of a customer of the operator](#dh-2100))
- <a id="dh-2005"></a>**DH-2005** The sign-up page says that the data holder is a demonstration and that the consumer must enter only invented details. ([Judgement: no rule for the domain of the email address](#dh-2102))
- <a id="dh-2006"></a>**DH-2006** The sign-up page shows an example email address on the reserved domain `.test`, such as `name@example.test`. ([RFC 6761, section 6.2][rfc6761-test]; [Judgement: no rule for the domain of the email address](#dh-2102))
- <a id="dh-2007"></a>**DH-2007** The data holder does not refuse an email address on a domain other than `.test`. ([Judgement: no rule for the domain of the email address](#dh-2102))
- <a id="dh-2008"></a>**DH-2008** When the data holder refuses a sign-up value, the page shows the error at its field and in an error summary. ([WCAG 2.2, SC 3.3.1][wcag-3-3-1])
- <a id="dh-2009"></a>**DH-2009** Each sign-up error's text is in plain language and comes from the site API. The text for an invalid last name, for example, is "Enter a last name of 1 to 100 characters". ([plain language in a consumer UI](../../../web/packages/ui/design/content.md#ui-0142); [the plain-language detail of a field error](online-bank-site-api.md#dh-1736))
- <a id="dh-2010"></a>**DH-2010** When another customer of the brand already uses the email address, the page shows the refusal at the email address field. The text says that the address is in use and that the consumer can sign in or enter a different address. ([the uniqueness of the email address](operator-interface.md#dh-0736))
- <a id="dh-2011"></a>**DH-2011** A successful sign-up starts a session for the new customer. ([Judgement: a sign-up starts a session](#dh-2103))
- <a id="dh-2012"></a>**DH-2012** After a successful sign-up, the site shows the new customer number on its own page, with a copy button. ([Judgement: a sign-up starts a session](#dh-2103))
- <a id="dh-2013"></a>**DH-2013** The customer number page says that the consumer signs in to the site with this number or the email address. ([CDS: User Identifiers][cds-user-identifiers])
- <a id="dh-2014"></a>**DH-2014** The customer number page says that an app that collects the consumer's data under the Consumer Data Right asks for the email address or this number, and then for a one-time password that the brand sends to the email address. ([CDS: User Identifiers][cds-user-identifiers]; [the OTP by email](consumer-authentication.md#dh-1220))
- <a id="dh-2015"></a>**DH-2015** A new customer has no account, because the data holder opens none at sign-up. The consumer can then [open an account on the site](online-bank-site-accounts.md#dh-2210), or the operator can open one. ([Judgement: no account at a sign-up](#dh-2101))

## Sign-in and sign-out

- <a id="dh-2016"></a>**DH-2016** The sign-in page asks for the email address or customer number in one field, and for a password. ([the user identifiers](consumer-authentication.md#dh-1200); [WCAG 2.2, SC 3.3.8][wcag-3-3-8])
- <a id="dh-2017"></a>**DH-2017** The sign-in page's identifier field has `autocomplete="username"`. ([WCAG 2.2, SC 1.3.5][wcag-1-3-5])
- <a id="dh-2018"></a>**DH-2018** The sign-in page's password field has `type="password"` and `autocomplete="current-password"`. ([WCAG 2.2, SC 1.3.5][wcag-1-3-5])
- <a id="dh-2019"></a>**DH-2019** The consumer can paste into every field of the sign-in page, and a password manager can fill every field. ([WCAG 2.2, SC 3.3.8][wcag-3-3-8])
- <a id="dh-2020"></a>**DH-2020** The sign-in page accepts any password. ([Judgement: the page does not send the password](#dh-2104))
- <a id="dh-2021"></a>**DH-2021** When the password field is empty, the sign-in page refuses the sign-in without sending a request, and says that any password works. ([Judgement: the page does not send the password](#dh-2104); [the exception for a check in the browser](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0325))
- <a id="dh-2022"></a>**DH-2022** The sign-in page sends only the user identifier to the data holder, never the password. ([Judgement: the page does not send the password](#dh-2104))
- <a id="dh-2023"></a>**DH-2023** When the user identifier is a customer's email address or customer number, the data holder starts a session for that customer. ([the user identifiers](consumer-authentication.md#dh-1200))
- <a id="dh-2024"></a>**DH-2024** When no customer matches the user identifier, the data holder refuses the sign-in. The page says "We could not sign you in. Check your email address or customer number". ([Judgement: a plain-language refusal that does not hide unknown user identifiers](#dh-2105))
- <a id="dh-2025"></a>**DH-2025** The refusal for an unknown user identifier is the same for an email address and a customer number. Thus the sign-in shows which email addresses and customer numbers exist. ([Judgement: a plain-language refusal that does not hide unknown user identifiers](#dh-2105))
- <a id="dh-2026"></a>**DH-2026** Each page that shows a customer's data needs a session. The accounts page, for example, needs one. ([Judgement: one session cookie for a consumer UI with a sign-in (ADR 0014)][adr-0014])
- <a id="dh-2027"></a>**DH-2027** When the consumer opens a page that needs a session and the browser has no valid session, the site shows the sign-in page. ([Judgement: one session cookie for a consumer UI with a sign-in (ADR 0014)][adr-0014])
- <a id="dh-2028"></a>**DH-2028** When a session has ended, the sign-in page says that the data holder signed the consumer out. ([the session-ended type](../../../pkg/platform/problem/DESIGN.md#prob-0010); [the response to an ended session](online-bank-site-api.md#dh-1744))
- <a id="dh-2029"></a>**DH-2029** Each page of the site shows whether the consumer is signed in. ([CDR Rules][cdr-rules], rule 1.15(1)(f))
- <a id="dh-2030"></a>**DH-2030** When the consumer is signed in, each page's header has these items. ([CDR Rules][cdr-rules], rule 1.15(1)(f): "prominently displayed and readily accessible")
  - a link to [the accounts page](online-bank-site-accounts.md#dh-2200)
  - a link "Data sharing" to [the consumer dashboard](consumer-dashboard.md#dh-1900)
  - a control to sign out
- <a id="dh-2031"></a>**DH-2031** After a successful sign-in, the site shows the accounts page. After a sign-out, the site shows the sign-in page. ([Judgement: the accounts page after a sign-in, the sign-in page after a sign-out](#dh-2117))
- <a id="dh-2032"></a>**DH-2032** A sign-out ends the session. ([OWASP ASVS 5.0, 7.4.1][asvs-v7])

## Session

- <a id="dh-2034"></a>**DH-2034** The session cookie holds only the session ID. The browser receives no token and no customer number. ([Judgement: one session cookie for a consumer UI with a sign-in (ADR 0014)][adr-0014])
- <a id="dh-2036"></a>**DH-2036** Each sign-in and sign-up starts a new session with a new session ID. ([OWASP ASVS 5.0, 7.2.4][asvs-v7]; [OWASP Session Management Cheat Sheet][owasp-session])
- <a id="dh-2038"></a>**DH-2038** A session ends 24 hours after its start. ([OWASP ASVS 5.0, 7.1.1 and 7.1.2][asvs-v7]; [WCAG 2.2, SC 2.2.1][wcag-2-2-1]; [Judgement: no inactivity timeout](#dh-2107))
- <a id="dh-2039"></a>**DH-2039** A session has no inactivity timeout. ([Judgement: no inactivity timeout](#dh-2107))
- <a id="dh-2041"></a>**DH-2041** The data holder keeps at most 10,000 sessions that have not ended. ([Judgement: sessions in the memory of the process](#dh-2106))
- <a id="dh-2042"></a>**DH-2042** When the data holder has 10,000 sessions that have not ended and has no [free place for the request](../../../pkg/platform/websession/DESIGN.md#sess-0006), it refuses a sign-up or a sign-in with 503. A refused sign-up creates no customer. ([Judgement: sessions in the memory of the process](#dh-2106))
- <a id="dh-2045"></a>**DH-2045** When the data holder no longer has a session's customer, the session is not valid. The data holder ends it at the session's next request, even a read of the session. ([Judgement: a session ends when the data holder does not have its customer](#dh-2112))
- <a id="dh-2046"></a>**DH-2046** The session cookie's name is `__Host-bank-session-<DATA_HOLDER_BRAND_ID>`, where the ID is the instance's `dataHolderBrandId`. ([RFC 6265bis, section 4.1.3.2][rfc6265bis-host]; [Judgement: a `__Host-` session cookie with the brand ID in its name](#dh-2108))
- <a id="dh-2047"></a>**DH-2047** The session cookie has `SameSite=Strict`. ([OWASP Session Management Cheat Sheet][owasp-session]; [the attributes of a session cookie](../../../pkg/platform/websession/DESIGN.md#sess-0009))
- <a id="dh-2050"></a>**DH-2050** The response to a sign-out has no `Clear-Site-Data` header. ([MDN: Clear-Site-Data][mdn-clear-site-data]; [Judgement: no `Clear-Site-Data` at a sign-out](#dh-2109))
- <a id="dh-2051"></a>**DH-2051** The site's only protection against cross-site request forgery is [refusing cross-origin changes](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0005). The site has no CSRF token. ([OWASP CSRF Prevention Cheat Sheet][owasp-csrf]; [Judgement: CSRF protection by the origin check](#dh-2110))
- <a id="dh-2052"></a>**DH-2052** Sign-up, sign-in and sign-out are not `GET` requests, so the refusal of cross-origin changes applies to them too. ([OWASP CSRF Prevention Cheat Sheet][owasp-csrf]; [Judgement: CSRF protection by the origin check](#dh-2110))

## Separation from the CDR authentication

The sign-in of the site asks for a password, and the CDR authentication does not. These rules keep the two apart so that the consumer does not confuse them.

- <a id="dh-2053"></a>**DH-2053** The sign-in page shows a note above the form. ([CDS: Common Authentication Standards][cds-cx-authentication]; [Judgement: a note on the sign-in, and no links to the CDR authentication](#dh-2111))
- <a id="dh-2054"></a>**DH-2054** The note on the sign-in page is styled differently from the lock note on the consumer pages. ([Judgement: a note on the sign-in, and no links to the CDR authentication](#dh-2111))
- <a id="dh-2055"></a>**DH-2055** The note on the sign-in page says: "This is <brand name> online banking. This is a demonstration bank: any password works here, and you must not use a real password. When an app asks for your <brand name> data under the Consumer Data Right, you do not sign in here. <brand name> then asks only for your email address or customer number and a one-time password, and never for your password". ([CDS: Common Authentication Standards][cds-cx-authentication]: Authentication: Passwords; [Judgement: a note on the sign-in, and no links to the CDR authentication](#dh-2111))
- <a id="dh-2056"></a>**DH-2056** The sign-in page's title is "Sign in - <brand name> online banking". ([the titles of the site](online-bank-site.md#dh-1831); [Judgement: a note on the sign-in, and no links to the CDR authentication](#dh-2111))
- <a id="dh-2057"></a>**DH-2057** The sign-in page's heading is "Sign in to online banking". ([Judgement: a note on the sign-in, and no links to the CDR authentication](#dh-2111))
- <a id="dh-2058"></a>**DH-2058** The site and the consumer pages are on different origins. ([the site's own listener](#dh-2063); [Judgement: a note on the sign-in, and no links to the CDR authentication](#dh-2111))
- <a id="dh-2059"></a>**DH-2059** The site has no link to the consumer pages. ([Judgement: a note on the sign-in, and no links to the CDR authentication](#dh-2111))
- <a id="dh-2060"></a>**DH-2060** The consumer pages have no link to the site. ([CDS: Common Authentication Standards][cds-cx-authentication]: Authentication: Friction)
- <a id="dh-2061"></a>**DH-2061** The consumer pages are unchanged when the browser has a site session. For example, they keep their titles and headings. ([Judgement: a note on the sign-in, and no links to the CDR authentication](#dh-2111))
- <a id="dh-2062"></a>**DH-2062** A site session does not replace a step of the CDR authentication, and a CDR authentication does not start a site session. ([Judgement: a note on the sign-in, and no links to the CDR authentication](#dh-2111))

## Listener

The site is a web UI. The [web UI library specification](../../../pkg/platform/consolehttp/DESIGN.md) sets the rules for its `Host` allowlist, browser security, cache headers and routes. The settings below are the site's own choices.

- <a id="dh-2063"></a>**DH-2063** The site has its own listener, separate from the public and internal listeners. ([Judgement: a listener of its own for the site](#dh-2113))
- <a id="dh-2064"></a>**DH-2064** The setting `BANK_SITE_ENABLED` [turns the site on](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0002). ([Judgement: the `BANK_SITE_` prefix for the site settings](#dh-2114))
- <a id="dh-2065"></a>**DH-2065** The setting `BANK_SITE_ALLOWED_HOSTS` is the site's [`Host` allowlist](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0003), with [the `Host` header values](../../../pkg/platform/hostallowlist/DESIGN.md#host-0001), for example `localhost:8185`. ([Judgement: the `BANK_SITE_` prefix for the site settings](#dh-2114))
- <a id="dh-2066"></a>**DH-2066** The site's listener uses TLS, with the public listener's certificate and key. ([Judgement: TLS on the site with the certificate of the public listener](#dh-2115))
- <a id="dh-2067"></a>**DH-2067** The site's listener uses [the CDR listeners' TLS versions and cipher suites](api-standards.md#dh-0460). ([Judgement: TLS on the site with the certificate of the public listener](#dh-2115))
- <a id="dh-2068"></a>**DH-2068** The site's listener does not request a client certificate. ([Judgement: TLS on the site with the certificate of the public listener](#dh-2115))
- <a id="dh-2069"></a>**DH-2069** The site's responses have no `Strict-Transport-Security` header. ([RFC 6797, Appendix B][rfc6797-b]; [Judgement: no HSTS on the site](#dh-2116))
- <a id="dh-2070"></a>**DH-2070** The site sets one cookie: [the session cookie](#dh-2046). ([Judgement: one session cookie for a consumer UI with a sign-in (ADR 0014)][adr-0014])
- <a id="dh-2071"></a>**DH-2071** The site's listener serves the brand's styles, logo and mark at [the public listener's paths](authorisation.md#dh-2090). ([Judgement: brand files at fixed paths under `/brand/`](authorisation.md#dh-2120))
- <a id="dh-2072"></a>**DH-2072** The site's listener serves each of the brand's photos at `/brand/<file name>`, for example `/brand/hero.webp`. ([Judgement: brand files at fixed paths under `/brand/`](authorisation.md#dh-2120))
- <a id="dh-2073"></a>**DH-2073** The site's listener serves the fonts in the data holder's fixed set. ([the fixed set of fonts](../../../pkg/platform/branddir/DESIGN.md#brand-0012))
- <a id="dh-2074"></a>**DH-2074** The brand files, photos and fonts on the site's listener are subject to the site's [`Host` allowlist](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0004) and [response headers](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0007). ([Judgement: a strict CSP with Trusted Types](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0020))
- <a id="dh-2075"></a>**DH-2075** The data holder starts the site's listener only when the site is on, in the process that runs the APIs. ([Judgement: a listener of its own for the site](#dh-2113))
- <a id="dh-2076"></a>**DH-2076** A process that runs only the workers needs no site settings. ([a process needs only the settings that it uses](non-functional-requirements.md#dh-0010))

## Judgements

### <a id="dh-2100"></a>DH-2100 The sign-up is a create of a customer of the operator

- Kind: choice
- Basis: Step 3.3. The CDR Rules require records of authorisations and their withdrawals (rule 9.3) but none of how a person became a customer ([CDR Rules][cdr-rules]).
- Reason: One use case then applies the operator's rules to sign-up by construction. A field needs a rule or a reader that uses it ([ADR 0021][adr-0021]), and nothing uses the channel.

### <a id="dh-2101"></a>DH-2101 No account at a sign-up

- Kind: choice
- Basis: Step 3.3. The CDS has no rule for a data holder's online web site.
- Reason: The consumer chooses the product, as at a real bank. A new customer of the site therefore cannot authorise sharing until the customer has an open account ([CDR Rules][cdr-rules], rule 1.10B(1)(b)).

### <a id="dh-2102"></a>DH-2102 No rule for the domain of the email address

- Kind: choice
- Basis: Step 3.3. [RFC 6761, section 6.2][rfc6761-test] reserves `.test` for tests, and the operator interface has no domain rule.
- Reason: The lab's mail sink delivers no email. A rule only for the site would make sign-up differ from the operator's create, so only the page text asks for an invented address.

### <a id="dh-2103"></a>DH-2103 A sign-up starts a session

- Kind: choice
- Basis: Step 3.3. The CDS has no rule for a data holder's online web site.
- Reason: A sign-up that starts a session saves the consumer a step. The page with the new customer number shows first, so the consumer still sees the number.

### <a id="dh-2104"></a>DH-2104 The page does not send the password

- Kind: choice
- Basis: Step 3.3. The site is lab-only and checks no password ([production gaps][production-gaps]).
- Reason: A person can type a real password out of habit. When the page does not send it, no password reaches the data holder, its database or its telemetry. An API that refuses a `password` field proves this, and an API that ignores the field cannot.

### <a id="dh-2105"></a>DH-2105 A plain-language refusal that does not hide unknown user identifiers

- Kind: choice
- Basis: Step 3.3. The CDR authentication hides which user identifiers exist ([CDS: One-Time Password Credential Requirements][cds-otp]; [no email for an unknown user identifier](consumer-authentication.md#dh-1223)), and the CDS has no rule for the site.
- Reason: With any password accepted, each sign-in that needs only the user identifier shows which email addresses and customer numbers exist, so a refusal that hides them protects nothing. The site is lab-only and its data is invented, and plain-language text helps the consumer more.

### <a id="dh-2106"></a>DH-2106 Sessions in the memory of the process

- Kind: choice
- Basis: Step 3.2. A server-side session ends at sign-out without a revocation list ([OWASP ASVS 5.0, 7.4.1][asvs-v7]), and [RFC 10017, section 7.1][rfc10017-cookie-session] permits a cookie session for an application on one domain without OAuth.
- Reason: The lab runs one instance of each brand, so an in-memory store with the same limit as the authorisation sessions is the simplest, and the [production gaps][production-gaps] describe the shared store that production needs. A full store refuses a new session, so that many sign-ins cannot end other consumers' sessions, but a request that replaces its own valid session needs no new place. That session ends only when the new session starts, so a failed sign-in or sign-up keeps it, as with a store that is not full.

### <a id="dh-2107"></a>DH-2107 No inactivity timeout

- Kind: gap
- Basis: Step 3.2. [OWASP ASVS 5.0, 7.3.1][asvs-v7] requires an inactivity timeout. A time limit longer than 20 hours needs no warning or extension ([WCAG 2.2, SC 2.2.1][wcag-2-2-1]).
- Reason: The lab has no value to protect, and a short timeout only interrupts a demonstration. The [production gaps][production-gaps] record the site's sign-in.

### <a id="dh-2108"></a>DH-2108 A `__Host-` session cookie with the brand ID in its name

- Kind: choice
- Basis: Step 3.2. Cookies are not isolated by port ([RFC 6265, section 8.5][rfc6265-8-5]), so in the lab the browser sends each site's cookie to the consumer pages, the consoles and the other sites. The `__Host-` prefix is the recommendation for a session ID ([OWASP Session Management Cheat Sheet][owasp-session]).
- Reason: A name that the consumer pages do not use keeps the two apart. The brand ID in the name stops a sign-in at one brand from replacing another brand's session in the same browser. With no expiry on the cookie, the server sets the lifetime.

### <a id="dh-2109"></a>DH-2109 No `Clear-Site-Data` at a sign-out

- Kind: choice
- Basis: Step 3.2. `Clear-Site-Data: "cookies"` affects the entire registered domain ([MDN: Clear-Site-Data][mdn-clear-site-data]).
- Reason: In the lab, all UIs are on `localhost`, so the header would also remove the cookie of a CDR authentication flow in progress.

### <a id="dh-2110"></a>DH-2110 CSRF protection by the origin check

- Kind: choice
- Basis: Step 3.2. Fetch Metadata is the primary protection against CSRF for modern browsers, with the check of `Origin` as the fallback ([OWASP CSRF Prevention Cheat Sheet][owasp-csrf]). [Go: CrossOriginProtection][go-crossoriginprotection] does both, and the design system supports modern browsers only ([the supported browsers](../../../web/packages/ui/design/layout.md#ui-0096)).
- Reason: The check also applies to sign-in, so login CSRF needs no session before sign-in. A different lab port is a different origin, so the check also refuses a change from another lab UI.

### <a id="dh-2111"></a>DH-2111 A note on the sign-in, and no links to the CDR authentication

- Kind: choice
- Basis: Step 3.1. The friction standard forbids a reference to a different service in the authentication flow, and the CDS leaves the phrasing of the password statement to the data holder ([CDS: Common Authentication Standards][cds-cx-authentication]: Authentication: Friction, Authentication: Passwords).
- Reason: A consumer must not learn to enter a password when a data recipient starts the CDR authentication, so the note is on the site and the consumer pages do not change. The data recipient starts the authorisation flow, so the site has no link to it. The CDR authentication always asks for the user identifier and the one-time password, and it never uses a site session.

### <a id="dh-2112"></a>DH-2112 A session ends when the data holder does not have its customer

- Kind: choice
- Basis: Step 3.3. The CDS has no rule for a data holder's online web site.
- Reason: The account routes already refuse a session whose customer no longer exists, and one rule for every route is simplest.

### <a id="dh-2113"></a>DH-2113 A listener of its own for the site

- Kind: choice
- Basis: Step 3.3. The site is lab-only, and the CDS sets the rules for the public listener ([CDS: CORS][cds-cors]). An origin is the scheme, the host and the port ([RFC 6454, section 4][rfc6454-origin]). [ADR 0025][adr-0025] keeps the site on its own listener.
- Reason: A separate port gives the site an origin that differs from the consumer pages, without changing the PKI or the lab DNS. On the public listener, the site would also need exceptions to the CORS rule and to the CDR APIs' not-found rule. The site's port is in [the instance's port block](deployment.md#dh-1310).

### <a id="dh-2114"></a>DH-2114 The `BANK_SITE_` prefix for the site settings

- Kind: choice
- Basis: Step 3.3. The [web UI library](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0002) defines a setting that turns a web UI on and an allowlist setting, but does not name them.
- Reason: The names follow `CONSOLE_ENABLED` and `INTERNAL_ALLOWED_HOSTS`. `BANK_SITE` says what the listener serves, and differs from the CDR names "public" and "secure".

### <a id="dh-2115"></a>DH-2115 TLS on the site with the certificate of the public listener

- Kind: choice
- Basis: Step 3.2. The `__Host-` prefix of the session cookie requires the `Secure` attribute ([RFC 6265bis, section 4.1.3.2][rfc6265bis-host]).
- Reason: A real online bank uses HTTPS. Each instance's public certificate already has the host name `localhost`, so the PKI does not change, and one TLS configuration for all TLS listeners is simplest.

### <a id="dh-2116"></a>DH-2116 No HSTS on the site

- Kind: choice
- Basis: Step 3.2. A browser applies an HSTS policy to every port of the host ([RFC 6797, Appendix B][rfc6797-b]).
- Reason: In the lab, all listeners are on `localhost`, and the consoles and the operator interfaces use plain HTTP, so an HSTS policy from the site would block them in the browser.

### <a id="dh-2117"></a>DH-2117 The accounts page after a sign-in, the sign-in page after a sign-out

- Kind: choice
- Basis: Step 3.3. The CDS has no rule for a data holder's online web site.
- Reason: A consumer signs in to see the accounts, so the accounts page comes first. After a sign-out, the sign-in page lets the consumer sign in again immediately.

[adr-0014]: ../../../docs/adr/0014-web-uis-as-embedded-react-single-page-applications.md
[adr-0021]: ../../../docs/adr/0021-record-one-business-fact-in-each-event-type.md
[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[asvs-v7]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x16-V7-Session-Management.md
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-cors]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cors
[cds-cx-authentication]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_common-authentication-standards
[cds-otp]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#one-time-password-credential-requirements
[cds-user-identifiers]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#user-identifiers
[go-crossoriginprotection]: https://pkg.go.dev/net/http#CrossOriginProtection
[mdn-clear-site-data]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Clear-Site-Data
[owasp-csrf]: https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html
[owasp-session]: https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html
[production-gaps]: ../../../docs/production-gaps.md
[rfc10017-cookie-session]: https://www.rfc-editor.org/rfc/rfc10017#section-7.1
[rfc6265-8-5]: https://www.rfc-editor.org/rfc/rfc6265#section-8.5
[rfc6265bis-host]: https://datatracker.ietf.org/doc/html/draft-ietf-httpbis-rfc6265bis#section-4.1.3.2
[rfc6761-test]: https://www.rfc-editor.org/rfc/rfc6761#section-6.2
[rfc6797-b]: https://www.rfc-editor.org/rfc/rfc6797#appendix-B
[wcag-1-3-5]: https://www.w3.org/TR/WCAG22/#identify-input-purpose
[wcag-2-2-1]: https://www.w3.org/TR/WCAG22/#timing-adjustable
[wcag-3-3-1]: https://www.w3.org/TR/WCAG22/#error-identification
[wcag-3-3-8]: https://www.w3.org/TR/WCAG22/#accessible-authentication-minimum
[rfc6454-origin]: https://www.rfc-editor.org/rfc/rfc6454#section-4
