# Mock data holder: Consumer authentication

This area covers how a consumer authenticates with a one-time password, the OTP email and a customer's user identifiers. [Authorisation](authorisation.md) defines the page that follows authentication, the [authorisation server library](../../../pkg/authserver/design/authorisation-request.md) defines the authorisation request that starts the flow, and the [email library](../../../pkg/platform/email/DESIGN.md) defines the OTP email's sender, parts and encoding.

## User identifiers

- <a id="dh-1200"></a>**DH-1200** A customer's customer number and email address are each a user identifier, and the consumer can enter either. ([CDS: User Identifiers][cds-user-identifiers]; [Judgement: two user identifiers in one field](#dh-1270))
- <a id="dh-1201"></a>**DH-1201** The data holder creates each customer's customer number, which has 8 decimal digits and is unique in the brand. For example, `40213307`. ([CDS: User Identifiers][cds-user-identifiers])
- <a id="dh-1202"></a>**DH-1202** A customer's email address is unique in the brand, ignoring case. For example, when a customer has `Jo@example.test`, no other customer of the brand can have `jo@example.test`. ([CDS: User Identifiers][cds-user-identifiers]; [Judgement: no case difference in an email address](#dh-1271))
- <a id="dh-1203"></a>**DH-1203** The data holder stores the email address as the consumer or lab operator entered it, and finds a customer by email address ignoring case. ([Judgement: no case difference in an email address](#dh-1271))
- <a id="dh-1204"></a>**DH-1204** A customer of a different brand can have the same email address. ([Judgement: no case difference in an email address](#dh-1271))
- <a id="dh-1205"></a>**DH-1205** The customer's email address is the channel for the one-time password (OTP). ([CDS: One-Time Password Credential Requirements][cds-otp]; [CDR Support: One Time Password (OTP)][support-otp]; [Judgement: the OTP by email, which the CDS does not permit as an authenticator](#dh-1276))
- <a id="dh-1206"></a>**DH-1206** When a user identifier contains `@`, the data holder treats it as an email address, and otherwise as a customer number. ([Judgement: two user identifiers in one field](#dh-1270))
- <a id="dh-1207"></a>**DH-1207** The data holder trims leading and trailing spaces from a user identifier before it looks up the customer. For example, ` 40213307 ` finds the customer `40213307`. ([Judgement: two user identifiers in one field](#dh-1270))

## Authentication pages

- <a id="dh-1210"></a>**DH-1210** The only authentication flow is Redirect to Web with an OTP. ([CDS: Fallback Authentication Flows][cds-fallback-flows])
- <a id="dh-1211"></a>**DH-1211** The first authentication page asks for the email address or customer number in one field, and nothing else. ([CDS: User Identifiers][cds-user-identifiers]; [Judgement: two user identifiers in one field](#dh-1270))
- <a id="dh-1212"></a>**DH-1212** The first page says that the data recipient does not need the consumer's password to obtain CDR data, and that the consumer must not enter a password. ([CDS: Common Authentication Standards][cds-cx-authentication])
- <a id="dh-2605"></a>**DH-2605** The first authentication page and the OTP page each show their password statement in a [note](../../../web/packages/ui/design/consumer-pages.md#ui-0384) below the card. ([Judgement: one design system for all UIs (ADR 0016)][adr-0016])
- <a id="dh-1213"></a>**DH-1213** The authentication pages never ask for a password. ([Judgement: no password on the authentication pages](#dh-1273))
- <a id="dh-1214"></a>**DH-1214** The authentication pages have no link for forgotten details, offer no other products or services and refer to no other documents. ([CDS: Redirect to Web with One Time Password][cds-cx-otp]; [CDS: Common Authentication Standards][cds-cx-authentication])
- <a id="dh-1215"></a>**DH-1215** The authentication pages name the data recipient by its brand name, which is the registration's `org_name`. ([CX Guidelines: Redirect to Web with One Time Password][cx-otp])
- <a id="dh-1216"></a>**DH-1216** Each authentication page has a control to cancel. When the consumer cancels, the authorisation flow ends with the error `access_denied`. ([CDR Support: Error scenarios and responses][support-error-scenarios]; [Judgement: `access_denied` at the end of an authentication](#dh-1275))

## One-time password

- <a id="dh-1220"></a>**DH-1220** When the consumer enters a customer's user identifier, the data holder generates an OTP and emails it to that customer's email address. ([CDS: One-Time Password Credential Requirements][cds-otp]; [Judgement: the OTP by email, which the CDS does not permit as an authenticator](#dh-1276))
- <a id="dh-1221"></a>**DH-1221** After the consumer enters a user identifier, the next page asks for the OTP. ([CDS: Redirect to Web with One Time Password][cds-cx-otp])
- <a id="dh-2604"></a>**DH-2604** The OTP page has a single field for the OTP, with `autocomplete="one-time-code"`, rather than one field for each digit. ([WCAG 2.2, SC 3.3.8][wcag-3-3-8]; [Judgement: one field for the OTP](#dh-2612))
- <a id="dh-1222"></a>**DH-1222** When the consumer enters the correct OTP, the data holder authenticates that OTP's customer, and the authorisation is then for that customer. ([CDS: One-Time Password Credential Requirements][cds-otp])
- <a id="dh-1223"></a>**DH-1223** When no customer has the user identifier, the data holder sends no email and shows the same OTP page, on which no OTP is correct. ([CDS: One-Time Password Credential Requirements][cds-otp]; [Judgement: no enumeration of user identifiers](#dh-1274))
- <a id="dh-1224"></a>**DH-1224** An OTP has 6 decimal digits from a cryptographic random source, unless a [fixed OTP](#dh-1264) applies, in which case the OTP is the fixed value. ([CDS: One-Time Password Credential Requirements][cds-otp]; [Judgement: an OTP of 6 digits for 5 minutes, with 3 entries at most](#dh-1277))
- <a id="dh-1225"></a>**DH-1225** An OTP is valid for 5 minutes. ([CDS: One-Time Password Credential Requirements][cds-otp]; [Judgement: an OTP of 6 digits for 5 minutes, with 3 entries at most](#dh-1277))
- <a id="dh-1226"></a>**DH-1226** An OTP is valid for one use only, and only in the authorisation flow that generated it. ([CDS: One-Time Password Credential Requirements][cds-otp])
- <a id="dh-1227"></a>**DH-1227** The OTP page shows how long the OTP is valid, for example that it is valid for 5 minutes. ([CDS: Redirect to Web with One Time Password][cds-cx-otp])
- <a id="dh-1228"></a>**DH-1228** The consumer can request a new OTP on the OTP page, which invalidates the previous OTP. ([CX Guidelines: Redirect to Web with One Time Password][cx-otp])
- <a id="dh-1229"></a>**DH-1229** The data holder sends at most 3 OTPs in one authorisation flow. ([CX Guidelines: Redirect to Web with One Time Password][cx-otp]; [Judgement: an OTP of 6 digits for 5 minutes, with 3 entries at most](#dh-1277))
- <a id="dh-1230"></a>**DH-1230** After 3 incorrect OTP entries in one authorisation flow, the flow ends with the error `access_denied`. ([CDR Support: One Time Password (OTP)][support-otp]; [CDR Support: Error scenarios and responses][support-error-scenarios]; [Judgement: an OTP of 6 digits for 5 minutes, with 3 entries at most](#dh-1277); [Judgement: `access_denied` at the end of an authentication](#dh-1275))
- <a id="dh-1231"></a>**DH-1231** When the data holder cannot send the OTP email, the authorisation flow ends with the error `temporarily_unavailable`. ([RFC 6749, section 4.1.2.1][rfc6749-authorisation-errors])
- <a id="dh-1232"></a>**DH-1232** When the consumer does not complete the authorisation flow, the flow [ends 10 minutes after the authorisation request](../../../pkg/authserver/design/authorisation-request.md#auth-0103). The data holder then shows an error page. ([the end of an authorisation flow](../../../pkg/authserver/design/authorisation-request.md#auth-0103))
- <a id="dh-1233"></a>**DH-1233** A correct OTP entry achieves the level of assurance `urn:cds.au:cdr:2`, and the time of that entry is the authentication time. ([CDS: Levels of Assurance][cds-loa]; [Judgement: only the level of assurance urn:cds.au:cdr:2](../../../pkg/authserver/design/authorisation-request.md#auth-0121))

## OTP email

- <a id="dh-1240"></a>**DH-1240** The OTP email contains the OTP, the data recipient's brand name and how long the OTP is valid. ([CDS: One-Time Password Credential Requirements][cds-otp]; [CX Guidelines: Redirect to Web with One Time Password][cx-otp])
- <a id="dh-1241"></a>**DH-1241** The OTP email says that the OTP is only for sharing CDR data. ([CDS: One-Time Password Credential Requirements][cds-otp]; [CX Guidelines: Redirect to Web with One Time Password][cx-otp])
- <a id="dh-1242"></a>**DH-1242** The OTP email says that the data recipient does not need the consumer's password to obtain CDR data. ([CDS: Common Authentication Standards][cds-cx-authentication])
- <a id="dh-1243"></a>**DH-1243** The OTP email's subject does not contain the OTP. For example, "Your one-time password to share data with Acme Budget". ([Judgement: no OTP in the subject](#dh-1280))
- <a id="dh-1247"></a>**DH-1247** The plain text part and the HTML part of the OTP email carry the same information. ([the parts of an email](../../../pkg/platform/email/DESIGN.md#mail-0004); [Judgement: a multipart email with quoted-printable parts and inline styles](#dh-1282))
- <a id="dh-1251"></a>**DH-1251** The OTP email's only image is the brand directory's `logo.png`, embedded in the email, and the email loads no content from elsewhere. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="dh-1252"></a>**DH-1252** The HTML part's header shows the logo on the brand colour, and the logo's text alternative is the brand name. ([WCAG 2.2, SC 1.1.1][wcag-1-1-1])
- <a id="dh-1253"></a>**DH-1253** The HTML part uses only inline styles, with literal sRGB colours in hex notation taken from the brand's or the lab brand's tokens, and a system font stack. For example, `color: #1a3d2b`. ([caniemail: style element][caniemail-style]; [caniemail: CSS variables][caniemail-css-variables]; [caniemail: modern colour functions][caniemail-modern-colour]; [Judgement: a multipart email with quoted-printable parts and inline styles](#dh-1282))
- <a id="dh-1254"></a>**DH-1254** Each pair of text and background colours in the HTML part is one of the brand's [text and background role pairs](brand.md#dh-0343), or one of the lab brand's in the body of a dark brand's email. For example, the text colour on the brand colour. ([WCAG 2.2, SC 1.4.3][wcag-1-4-3])
- <a id="dh-1261"></a>**DH-1261** When the brand is [a dark brand](../../../web/packages/ui/design/tokens-and-brands.md#ui-0037), the HTML part's header uses the brand colour and its body uses the lab brand's colours, for example a light body below a dark header. ([an email of a dark brand](../../../web/packages/ui/design/tokens-and-brands.md#ui-0054))
- <a id="dh-1255"></a>**DH-1255** The OTP is text in the HTML part, not an image, so the consumer can copy it. ([WCAG 2.2, SC 3.3.8][wcag-3-3-8]; [Judgement: an OTP that the consumer can copy](#dh-1284))
- <a id="dh-1256"></a>**DH-1256** The OTP email has no link or button, offers no other products or services and refers to no other documents. ([CDS: Common Authentication Standards][cds-cx-authentication]; [CX Guidelines: Redirect to Web with One Time Password][cx-otp])
- <a id="dh-1257"></a>**DH-1257** Both parts of the OTP email include the [consumer pages' footer text](authorisation.md#dh-0837), without a link. ([Judgement: the footer text of the consumer pages in the email](#dh-1285))
- <a id="dh-1258"></a>**DH-1258** The HTML part sets the language `en-AU` on its `html` element and has a title. ([WCAG 2.2, SC 3.1.1][wcag-3-1-1]; [Judgement: web page accessibility rules for the HTML part of the email](#dh-1286))
- <a id="dh-1259"></a>**DH-1259** Each layout table in the HTML part has the role `presentation`. ([WCAG 2.2, SC 1.3.1][wcag-1-3-1]; [Judgement: web page accessibility rules for the HTML part of the email](#dh-1286))
- <a id="dh-1260"></a>**DH-1260** The data holder sends no email other than the OTP email. For example, it sends the consumer no email when an arrangement ends. ([CDR Rules][cdr-rules], rules 4.26A to 4.28; [Judgement: no email other than the OTP email](#dh-1287))

## Mail delivery and fixed OTPs

These rules are lab-only. A production data holder uses its own OTP channel.

- <a id="dh-1262"></a>**DH-1262** The data holder sends each OTP email through the SMTP server named in its configuration. ([CDS: One-Time Password Credential Requirements][cds-otp]; [Judgement: the OTP by email, which the CDS does not permit as an authenticator](#dh-1276))
- <a id="dh-1263"></a>**DH-1263** In the lab, the SMTP server is a mail sink that stores each email and delivers none. A lab user and the conformance tests read the OTP from the mail sink. ([Judgement: the OTP by email, which the CDS does not permit as an authenticator](#dh-1276))
- <a id="dh-1264"></a>**DH-1264** The configuration can define fixed OTPs: a list of email addresses, each with a 6-digit OTP. When a customer has one of these addresses, every OTP for that customer is the fixed value. ([Judgement: fixed OTPs for the OpenID conformance suite](#dh-1288))
- <a id="dh-1265"></a>**DH-1265** A fixed OTP ignores the case of the address. For example, the entry for `openid@mail.test` also applies to `OpenID@mail.test`. ([Judgement: fixed OTPs for the OpenID conformance suite](#dh-1288))
- <a id="dh-1266"></a>**DH-1266** A fixed OTP changes only the OTP's value. All other OTP rules still apply, and the email still goes to the customer. ([Judgement: fixed OTPs for the OpenID conformance suite](#dh-1288))
- <a id="dh-1267"></a>**DH-1267** When the configuration has no list of fixed OTPs, every OTP is random. The default is no list. ([Judgement: fixed OTPs for the OpenID conformance suite](#dh-1288))
- <a id="dh-1268"></a>**DH-1268** When an entry in the list of fixed OTPs is invalid, the data holder does not start. An entry is invalid when it lacks a valid email address, when its OTP does not have 6 digits, or when it repeats the address of an earlier entry. ([Judgement: fixed OTPs for the OpenID conformance suite](#dh-1288))

## Judgements

### <a id="dh-1270"></a>DH-1270 Two user identifiers in one field

- Kind: choice
- Basis: Step 3.3. The CDS requires an identifier "that can uniquely identify the customer and that is already known by the customer" ([CDS: User Identifiers][cds-user-identifiers]). It does not say how many identifiers a data holder accepts.
- Reason: A consumer knows their email address better than an 8-digit number that the data holder generates. A customer number has only digits and an email address always contains `@`, so one field needs no type selector. A pasted value can include spaces.

### <a id="dh-1271"></a>DH-1271 No case difference in an email address

- Kind: choice
- Basis: Step 3.3. An identifier must identify one customer ([CDS: User Identifiers][cds-user-identifiers]). The CDS sets no rule for the case of an email address.
- Reason: Most mail systems ignore the case of an address, and a consumer can type it in a different case. Each brand's data holder has its own database, so a different brand can have the same address.

### <a id="dh-1273"></a>DH-1273 No password on the authentication pages

- Kind: choice
- Basis: Step 3.3. The CDS does not permit a memorised secret as the single factor to achieve "LoA 2" ([CDS: Restricted Credentials][cds-restricted-credentials]).
- Reason: The OTP is the only factor, so the pages need no password. The online bank site's sign-in asks for a password, so a page that never asks for one is easy to tell apart.

### <a id="dh-1274"></a>DH-1274 No enumeration of user identifiers

- Kind: choice
- Basis: Step 3.3. The data holder "SHOULD implement additional controls to minimise the risk of enumeration attacks" ([CDS: One-Time Password Credential Requirements][cds-otp]). The CDS does not say which controls.
- Reason: Showing the same OTP page for every user identifier does not reveal which email addresses and customer numbers exist.

### <a id="dh-1275"></a>DH-1275 `access_denied` at the end of an authentication

- Kind: choice
- Basis: Step 3.2. The ACCC says that the data holder "should respond to the ADR (client) with an error outcome" for a cancel ([CDR Support: Error scenarios and responses][support-error-scenarios]). The CDS defines no error value.
- Reason: `access_denied` is the RFC 6749 value for a resource owner who denies the request ([RFC 6749, section 4.1.2.1][rfc6749-authorisation-errors]). A flow that ends after incorrect OTPs gets the same value, because the consumer did not authenticate.

### <a id="dh-1276"></a>DH-1276 The OTP by email, which the CDS does not permit as an authenticator

- Kind: gap
- Basis: Step 1. Data holders "MUST ONLY support authenticator types as permitted by the Authentication levels (AL) requirements defined in [DigitalID-Accreditation]" ([CDS: Baseline Credential Requirements][cds-baseline-credentials]). The AL Table lists the kinds of authenticator ([Digital ID (Accreditation) Data Standards 2024, section 3.1][digital-id-standards]). An OTP by email is none of them: the single-factor OTP device is "a device that generates and displays OTPs, including hardware devices, SMS or software‑based OTP generators", and "Out-of-band verification: must not use email" (sections 1.4 and 3.11). [CDR Support: One Time Password (OTP)][support-otp] says that the mechanism "is at the discretion of the DH", and only recommends no OTP by email when the email address is the customer ID. That article does not mention the baseline rule, and the CDS comes first.
- Reason: The mock data holder deliberately keeps the OTP by email because it simplifies testing and automation. Lab users, scripts, the conformance tests and the OpenID conformance suite read the OTP from the mail sink without a manual step. A permitted type such as SMS would need a verified mobile number for each customer and a lab sink that tests can read. All customers are invented, and no real mailbox receives an OTP. One breached mailbox would expose both the user identifier and the OTP, so a production data holder needs a different authenticator.

### <a id="dh-1277"></a>DH-1277 An OTP of 6 digits for 5 minutes, with 3 entries at most

- Kind: choice
- Basis: Step 3.3. The CDS requires 4 to 6 digits and an expiry, and leaves the period to the data holder ([CDS: One-Time Password Credential Requirements][cds-otp]). The ACCC says that a limit on failed entries is good practice ([CDR Support: One Time Password (OTP)][support-otp]).
- Reason: 5 minutes is enough to read an email, and 3 entries against a 6-digit OTP give a guesser a chance of 3 in 1,000,000.

### <a id="dh-1280"></a>DH-1280 No OTP in the subject

- Kind: choice
- Basis: Step 3.3. No source sets a rule for an OTP email's subject.
- Reason: A device can show an email's subject on a locked screen, where someone else could read the OTP.

### <a id="dh-1282"></a>DH-1282 A multipart email with quoted-printable parts and inline styles

- Kind: choice
- Basis: Step 3.2. The best part of a `multipart/alternative` body is last ([RFC 2046, section 5.1.4][rfc2046-5-1-4]). Many clients do not support a `<style>` element, CSS variables or modern colour functions ([caniemail: style element][caniemail-style], [caniemail: CSS variables][caniemail-css-variables], [caniemail: modern colour functions][caniemail-modern-colour]).
- Reason: Quoted-printable keeps each line of a generated part within the 998-character limit. Most clients do not load a web font, so the logo carries the brand's look.

### <a id="dh-1284"></a>DH-1284 An OTP that the consumer can copy

- Kind: choice
- Basis: Step 3.2. An authentication must not require a cognitive function test, for example a transcription, unless a mechanism helps ([WCAG 2.2, SC 3.3.8][wcag-3-3-8]).
- Reason: A consumer who can copy the OTP does not have to transcribe it.

### <a id="dh-1285"></a>DH-1285 The footer text of the consumer pages in the email

- Kind: choice
- Basis: Step 3.3. No source requires a footer in an OTP email. The [footer of the consumer pages](authorisation.md#dh-0860) rests on the same reason.
- Reason: The email reproduces a bank's brand and, as with the pages, must not deceive anyone.

### <a id="dh-1286"></a>DH-1286 Web page accessibility rules for the HTML part of the email

- Kind: choice
- Basis: Step 3.2. WCAG requires a page's language and the structure of its content ([WCAG 2.2, SC 3.1.1][wcag-3-1-1], [SC 1.3.1][wcag-1-3-1]). WCAG covers web content, and an email is not a web page.
- Reason: A screen reader reads the HTML part as a document, so the web page rules apply.

### <a id="dh-1287"></a>DH-1287 No email other than the OTP email

- Kind: choice
- Basis: Step 3.3. The CDR Rules require notifying the accredited person when an authorisation ends (rule 4.26A) and updating the consumer dashboard (rule 4.27). The only notice to a consumer in rules 4.25 to 4.28 is for a secondary user (rule 4.28), who is out of scope ([CDR Rules][cdr-rules]).
- Reason: It is the simplest solution, and an email to the consumer can be added later.

### <a id="dh-1288"></a>DH-1288 Fixed OTPs for the OpenID conformance suite

- Kind: choice
- Basis: Step 3.3. No source defines a test feature for a mock data holder's authentication.
- Reason: The OpenID conformance suite's browser cannot read the mail sink and must authenticate without a manual step. Other customers keep a random OTP.

### <a id="dh-2612"></a>DH-2612 One field for the OTP

- Kind: choice
- Basis: Step 3.2. An authentication must not require a cognitive function test, for example a transcription, unless a mechanism helps ([WCAG 2.2, SC 3.3.8][wcag-3-3-8]).
- Reason: One field accepts an OTP that the consumer pastes or that the browser fills in. The OTP is one value, so it has one label and one error message.

[adr-0016]: ../../../docs/adr/0016-design-system-on-shadcn-base-ui-and-dtcg-tokens.md
[adr-0023]: ../../../docs/adr/0023-give-the-brand-of-a-data-holder-as-a-strict-brand-directory.md
[caniemail-css-variables]: https://www.caniemail.com/features/css-variables/
[caniemail-modern-colour]: https://www.caniemail.com/features/css-modern-color/
[caniemail-style]: https://www.caniemail.com/features/html-style/
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-baseline-credentials]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#baseline-credential-requirements
[cds-cx-authentication]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_common-authentication-standards
[cds-cx-otp]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_redirect-to-web-with-one-time-password
[cds-fallback-flows]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#fallback-authentication-flows
[cds-loa]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#levels-of-assurance-loas
[cds-otp]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#one-time-password-credential-requirements
[cds-restricted-credentials]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#restricted-credentials
[cds-user-identifiers]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#user-identifiers
[cx-otp]: https://cx.dsb.gov.au/authenticate/redirect-with-one-time-password
[digital-id-standards]: https://www.legislation.gov.au/F2024L01435/latest/text
[rfc2046-5-1-4]: https://www.rfc-editor.org/rfc/rfc2046#section-5.1.4
[rfc6749-authorisation-errors]: https://www.rfc-editor.org/rfc/rfc6749#section-4.1.2.1
[support-error-scenarios]: https://cdr-support.zendesk.com/hc/en-us/articles/5729181240591
[support-otp]: https://cdr-support.zendesk.com/hc/en-us/articles/6140553082255
[wcag-1-1-1]: https://www.w3.org/TR/WCAG22/#non-text-content
[wcag-1-3-1]: https://www.w3.org/TR/WCAG22/#info-and-relationships
[wcag-1-4-3]: https://www.w3.org/TR/WCAG22/#contrast-minimum
[wcag-3-1-1]: https://www.w3.org/TR/WCAG22/#language-of-page
[wcag-3-3-8]: https://www.w3.org/TR/WCAG22/#accessible-authentication-minimum
