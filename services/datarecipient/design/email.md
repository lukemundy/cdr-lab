# Mock data recipient: Email

This area covers the emails that the data recipient sends to a consumer: their content and presentation. [The notifications area](notifications.md#dr-1261) covers the content of the CDR receipts and notifications.

## Sending

- <a id="dr-0500"></a>**DR-0500** The data recipient sends each email through the SMTP server named in the setting `SMTP_ADDRESS`, from the address in the setting `MAIL_FROM`. Both settings are required and have no default. ([RFC 5321][rfc5321]; [Judgement: the same mail settings as the data holder](#dr-0550))
- <a id="dr-0501"></a>**DR-0501** The `From` header has the brand name as its display name and the `MAIL_FROM` address as its address. The header is valid for any brand name that the brand directory permits. ([RFC 5322, section 3.4][rfc5322-3-4]; [an email's sender name](../../../pkg/platform/email/DESIGN.md#mail-0001); [one valid `From` header](../../../pkg/platform/email/DESIGN.md#mail-0002))
- <a id="dr-0502"></a>**DR-0502** When the data recipient cannot send a sign-up email, the sign-up returns 503 and keeps no pending sign-up. Every branch of a sign-up sends an email, so the 503 does not reveal whether a member has the address. ([Judgement: no change without its email](#dr-0551))
- <a id="dr-0514"></a>**DR-0514** When the data recipient cannot send any other email, the request's response does not change and the request's span records the failure. For example, a reset request for an address that belongs to a member returns the same response when the mail server is down. ([OWASP ASVS 5.0, 6.3.8][asvs-v6])
- <a id="dr-0503"></a>**DR-0503** The response to a request that sends an email does not say whether the data recipient sent one. ([OWASP ASVS 5.0, 6.3.8][asvs-v6]; [the same response for every address](sign-up.md#dr-0307))

## Presentation

- <a id="dr-0504"></a>**DR-0504** Each email has a header with the brand's `logo.png` on the brand's header colour. ([a brand directory's logo](brand.md#dr-0113))
- <a id="dr-0515"></a>**DR-0515** The header of every email uses the brand's header colour with the header text colour, and the body of every email uses the lab brand's colours, whichever brand sends it. For example, a `basalt` email has a dark header and a light body. ([an email of a dark brand](../../../web/packages/ui/design/tokens-and-brands.md#ui-0054); [Judgement: a brand header and a lab body in each email](#dr-0552))
- <a id="dr-0516"></a>**DR-0516** Every pair of text and background colours in an email goes through the contrast checks. The header uses a brand pair, and the body uses lab brand pairs. ([WCAG 2.2, SC 1.4.3][wcag-1-4-3]; [a brand's text contrast](../../../web/packages/ui/design/tokens-and-brands.md#ui-0013))
- <a id="dr-0517"></a>**DR-0517** The HTML part of an email has no `color-scheme` meta element and no dark mode styles. ([Litmus: dark mode for email][litmus-dark-mode]; [Judgement: a brand header and a lab body in each email](#dr-0552))
- <a id="dr-0505"></a>**DR-0505** Each email has a plain text part and an HTML part with the same information, like the data holder's OTP email. ([the parts of an email](../../../pkg/platform/email/DESIGN.md#mail-0004); [the logo in a `multipart/related` body](../../../pkg/platform/email/DESIGN.md#mail-0005); [the transfer encoding](../../../pkg/platform/email/DESIGN.md#mail-0007))
- <a id="dr-0506"></a>**DR-0506** Each email ends with the password statement and the demonstration statement. ([the password statement](web-app.md#dr-0224); [the demonstration statement](web-app.md#dr-0225))
- <a id="dr-0507"></a>**DR-0507** Every email's text is in plain language. ([plain language in a consumer UI](../../../web/packages/ui/design/content.md#ui-0142))
- <a id="dr-0508"></a>**DR-0508** Each link in an email starts with the web app's base URI. ([the web app's base URI](web-app.md#dr-0207))
- <a id="dr-0509"></a>**DR-0509** An email's subject does not contain a token or a link. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password])

## Emails

- <a id="dr-0510"></a>**DR-0510** The verification email contains the verification link and how long it stays valid, and says that the consumer can ignore the email if they did not sign up. ([the verification link](sign-up.md#dr-0330))
- <a id="dr-0511"></a>**DR-0511** The email for an address that already belongs to a member says that someone tried to sign up with the address, and links to the sign-in page and the password reset request page. ([OWASP Authentication Cheat Sheet][owasp-authentication])
- <a id="dr-0512"></a>**DR-0512** The password reset email contains the reset link and how long it stays valid, and says that the password does not change if the member ignores the email. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password])
- <a id="dr-0513"></a>**DR-0513** The email for a changed password says that the membership's password changed, and that the member must reset the password again if they did not change it. ([OWASP ASVS 5.0, 6.3.7][asvs-v6])

## Judgements

### <a id="dr-0550"></a>DR-0550 The same mail settings as the data holder

- Kind: choice
- Basis: Step 3.3. The data holder sends its OTP email using the settings `SMTP_ADDRESS` and `MAIL_FROM` ([the email library's mail settings](../../../pkg/platform/email/DESIGN.md#mail-0008)).
- Reason: The same settings let a lab user configure mail the same way for both kinds of instance.

### <a id="dr-0551"></a>DR-0551 No change without its email

- Kind: choice
- Basis: Step 3.3. A pending sign-up that the consumer never receives serves no purpose.
- Reason: A 503 refusal tells the consumer to try again. A change without its email serves no purpose and is invisible to the consumer.

### <a id="dr-0552"></a>DR-0552 A brand header and a lab body in each email

- Kind: choice
- Basis: Step 3.2. Some email clients invert all colours in their dark mode, turning a dark email light with colours that no brand contrast check covered. An email without a dark mode meta element is left unchanged in Apple Mail ([Litmus: dark mode for email][litmus-dark-mode]).
- Reason: A light body is what every email client expects. A client that changes a light body uses its own dark colours, but no client turns a dark brand's body light using unchecked colours. The header keeps the header colour and the logo, so the member sees which brand sent the email.

[asvs-v6]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x15-V6-Authentication.md
[litmus-dark-mode]: https://www.litmus.com/blog/the-ultimate-guide-to-dark-mode-for-email-marketers
[owasp-authentication]: https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html
[owasp-forgot-password]: https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html
[rfc5321]: https://www.rfc-editor.org/rfc/rfc5321
[rfc5322-3-4]: https://www.rfc-editor.org/rfc/rfc5322#section-3.4
[wcag-1-4-3]: https://www.w3.org/TR/WCAG22/#contrast-minimum
