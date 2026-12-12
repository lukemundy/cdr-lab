# Mock data recipient: Sign-in

This area covers a member's sign-in, sign-out, session and password reset.

## Sign-in and sign-out

- <a id="dr-0400"></a>**DR-0400** The sign-in page asks for the email address and the password. ([WCAG 2.2, SC 3.3.8][wcag-3-3-8])
- <a id="dr-0401"></a>**DR-0401** The email address field has `autocomplete="username"`. The password field has `type="password"` and `autocomplete="current-password"`, plus a control that shows the password as text. ([WCAG 2.2, SC 1.3.5][wcag-1-3-5]; [NIST SP 800-63B-4, section 3.1.1.2][nist-63b-passwords])
- <a id="dr-0402"></a>**DR-0402** The consumer can paste into every field of the sign-in page, and a password manager can fill every field. ([WCAG 2.2, SC 3.3.8][wcag-3-3-8])
- <a id="dr-0403"></a>**DR-0403** The data recipient normalises the password to NFC before it compares it with the hash. ([NIST SP 800-63B-4, section 3.1.1.2][nist-63b-passwords])
- <a id="dr-0404"></a>**DR-0404** When the email address belongs to a member and the password matches the member's hash, the data recipient starts a session for that member. ([OWASP ASVS 5.0, 6.3.1][asvs-v6])
- <a id="dr-0405"></a>**DR-0405** When no member has the email address, or the password does not match, the data recipient refuses the sign-in. The page says "We could not sign you in. Check your email address and password. If you signed up, confirm your email address first". ([OWASP Authentication Cheat Sheet][owasp-authentication]; [Judgement: one refusal that hides the members](#dr-0450))
- <a id="dr-0406"></a>**DR-0406** The refusal for an email address with no member is identical to the refusal for an incorrect password in status, body and timing. For example, the data recipient calculates a hash even when no member has the address. ([OWASP ASVS 5.0, 6.3.8][asvs-v6]; [Judgement: one refusal that hides the members](#dr-0450))
- <a id="dr-0407"></a>**DR-0407** The data recipient does not lock a membership after failed sign-ins. ([OWASP Authentication Cheat Sheet][owasp-authentication]; [Judgement: no limit of failed sign-ins in the lab](#dr-0451))
- <a id="dr-0408"></a>**DR-0408** The sign-in page links to the password reset request page. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password])
- <a id="dr-0409"></a>**DR-0409** After a successful sign-in, the web app shows the home page, or the member details page when the member has no member details. ([the member details before every other page](sign-up.md#dr-0321))
- <a id="dr-0410"></a>**DR-0410** A sign-out ends the session, and the web app then shows the landing page. ([OWASP ASVS 5.0, 7.4.1][asvs-v7])
- <a id="dr-0411"></a>**DR-0411** No API operation that changes state is a `GET` request. For example, sign-in and saving the member details are not `GET` requests. ([refusing cross-origin changes](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0005); [OWASP CSRF Prevention Cheat Sheet][owasp-csrf])
- <a id="dr-0412"></a>**DR-0412** Every page and API operation that shows or changes a member's data needs a session. When the browser has no valid session, the web app shows the sign-in page. ([OWASP ASVS 5.0, 8.3.1][asvs-v8])
- <a id="dr-0413"></a>**DR-0413** When a session has ended, the sign-in page says that the data recipient signed the member out. ([the session-ended type](../../../pkg/platform/problem/DESIGN.md#prob-0010))

## Session

- <a id="dr-0422"></a>**DR-0422** Each sign-in starts a new session. ([OWASP ASVS 5.0, 7.2.4][asvs-v7]; [a new session ID that ends the request's session](../../../pkg/platform/websession/DESIGN.md#sess-0003))
- <a id="dr-0423"></a>**DR-0423** A session ends 24 hours after it starts and has no inactivity timeout. ([OWASP ASVS 5.0, 7.1.1 and 7.1.2][asvs-v7]; [WCAG 2.2, SC 2.2.1][wcag-2-2-1]; [Judgement: a session of 24 hours with no inactivity timeout](#dr-0452))
- <a id="dr-0425"></a>**DR-0425** The data recipient keeps sessions in process memory, at most 10,000 sessions that have not ended. A restart ends every session. ([Judgement: sessions in the memory of the process](#dr-0453))
- <a id="dr-0426"></a>**DR-0426** When the data recipient holds 10,000 sessions that have not ended and has no [free place for the request](../../../pkg/platform/websession/DESIGN.md#sess-0006), it refuses a sign-in with 503. ([Judgement: sessions in the memory of the process](#dr-0453))

## Session cookie

- <a id="dr-0430"></a>**DR-0430** The session cookie's name is `__Host-member-session-<DATA_RECIPIENT_BRAND_ID>`, using the instance's brand ID. ([RFC 6265bis, section 4.1.3.2][rfc6265bis-host]; [Judgement: a cookie name with the brand ID](#dr-0454))
- <a id="dr-0431"></a>**DR-0431** The session cookie has `SameSite=Lax`. ([a session cookie's attributes](../../../pkg/platform/websession/DESIGN.md#sess-0009); [Judgement: `SameSite=Lax` for the return from a data holder](#dr-0455))
- <a id="dr-0433"></a>**DR-0433** The response to a sign-out expires the session cookie and has no `Clear-Site-Data` header. ([expiring the session cookie](../../../pkg/platform/websession/DESIGN.md#sess-0011); [no `Clear-Site-Data` at the data holder's sign-out](../../dataholder/design/online-bank-site-sign-in.md#dh-2050))

## Password reset

- <a id="dr-0440"></a>**DR-0440** The password reset request page asks only for the email address. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password])
- <a id="dr-0441"></a>**DR-0441** The response to a reset request is identical for every email address in status and body. The page says that the member receives an email with a link when the address belongs to a member. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password]; [Judgement: the time of a response that sends an email](#dr-0456))
- <a id="dr-0442"></a>**DR-0442** When a member has the email address, a reset request sends [the password reset email](email.md#dr-0512); otherwise it sends no email. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password])
- <a id="dr-0443"></a>**DR-0443** A reset request does not change the password and does not lock the membership. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password])
- <a id="dr-0444"></a>**DR-0444** The reset link carries a 256-bit token from a cryptographic random source, in the URL fragment. The data recipient stores only the token's SHA-256 hash. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password]; [Judgement: a token in the fragment and a form on the page of the link](sign-up.md#dr-0355))
- <a id="dr-0445"></a>**DR-0445** A reset link is valid for 30 minutes and one use. A new reset request invalidates every earlier reset link of the member. The data recipient deletes each reset token within 24 hours after it ends. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password]; [Judgement: a verification link of 24 hours and a reset link of 30 minutes](sign-up.md#dr-0356))
- <a id="dr-0446"></a>**DR-0446** The reset link's page asks for a new password, which must follow the sign-up password rules. ([the password rules](sign-up.md#dr-0312); [the blocklist](sign-up.md#dr-0315))
- <a id="dr-0448"></a>**DR-0448** A successful reset changes the password, ends every session of the member and sends [the email for a changed password](email.md#dr-0513). It starts no session, and the web app then shows the sign-in page. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password]; [OWASP ASVS 5.0, 6.3.7 and 7.4.3][asvs-v7])
- <a id="dr-0449"></a>**DR-0449** When a reset link is invalid, expired or already used, the page says that the link does not work and that the member can ask for a new one. ([OWASP ASVS 5.0, 6.3.8][asvs-v6])

## Judgements

### <a id="dr-0450"></a>DR-0450 One refusal that hides the members

- Kind: choice
- Basis: Step 3.2. OWASP requires one generic refusal for an unknown user and an incorrect password ([OWASP Authentication Cheat Sheet][owasp-authentication]). The data holder reveals which identifiers exist, because its sign-in checks no password ([the data holder's refusal](../../dataholder/design/online-bank-site-sign-in.md#dh-2025)).
- Reason: Sign-up and reset also hide the members, so a refusal that revealed them would give the information back. The data recipient has a real password check, so the data holder's reason does not apply.

### <a id="dr-0451"></a>DR-0451 No limit of failed sign-ins in the lab

- Kind: gap
- Basis: Step 3.2. NIST requires a limit of at most 100 consecutive failed attempts for each account ([NIST SP 800-63B-4, section 3.2.2][nist-63b-rate-limit]). The lab services have no rate limit ([production gaps](../../../docs/production-gaps.md)).
- Reason: The lab has invented members only. A limit belongs to the rate limits that a production service needs.

### <a id="dr-0452"></a>DR-0452 A session of 24 hours with no inactivity timeout

- Kind: gap
- Basis: Step 3.2. ASVS lets the risk set the inactivity timeout ([OWASP ASVS 5.0, 7.3.1][asvs-v7]). WCAG requires a warning and an extension before a time limit of 20 hours or less ([WCAG 2.2, SC 2.2.1][wcag-2-2-1]). The data holder follows the same rule ([the data holder's lack of an inactivity timeout](../../dataholder/design/online-bank-site-sign-in.md#dh-2107)).
- Reason: ASVS requires an inactivity timeout, and the data recipient does not meet it. A time limit above 20 hours meets WCAG without a warning, and the lab has invented members only.

### <a id="dr-0453"></a>DR-0453 Sessions in the memory of the process

- Kind: choice
- Basis: Step 3.3. The data holder keeps its online bank site sessions in process memory ([the data holder's sessions in memory](../../dataholder/design/online-bank-site-sign-in.md#dh-2106)).
- Reason: The lab runs one instance of each brand, and a member signing in again after a restart is acceptable. A store in memory needs no table.

### <a id="dr-0454"></a>DR-0454 A cookie name with the brand ID

- Kind: choice
- Basis: Step 3.2. Cookies are not isolated by port ([RFC 6265, section 8.5][rfc6265-ports]), and the lab UIs share the host `localhost`.
- Reason: A different name for each brand stops one brand from replacing another brand's session in one browser. The name does not stop another lab app from reading the cookie, so the lab accepts the shared host as a production gap.

### <a id="dr-0455"></a>DR-0455 `SameSite=Lax` for the return from a data holder

- Kind: choice
- Basis: Step 3.2. A browser does not send a `Strict` cookie on a navigation from another site ([RFC 6265bis, section 5.6.7.1][rfc6265bis-samesite]). The authorisation flow returns the consumer from the data holder to the data recipient by navigation.
- Reason: With `Strict`, a deployment that gives each participant its own host loses the session on the return from the data holder. `Lax` sends the cookie only on a navigation with a safe method, and changes need an unsafe method ([the requests that are not `GET`](#dr-0411)).

### <a id="dr-0456"></a>DR-0456 The time of a response that sends an email

- Kind: gap
- Basis: Step 3.2. ASVS Level 3 requires that response timing does not reveal which accounts exist ([OWASP ASVS 5.0, 6.3.8][asvs-v6]). The data recipient sends an email during the request.
- Reason: A reset request for an address that belongs to a member sends an email, and a request for any other address sends none, so the timings differ. A sign-up sends one of two emails, so its timings are nearly the same. The lab accepts the difference.

[asvs-v6]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x15-V6-Authentication.md
[asvs-v7]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x16-V7-Session-Management.md
[asvs-v8]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x17-V8-Authorization.md
[nist-63b-passwords]: https://pages.nist.gov/800-63-4/sp800-63b/authenticators/#passwordver
[nist-63b-rate-limit]: https://pages.nist.gov/800-63-4/sp800-63b/authenticators/#throttle
[owasp-authentication]: https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html
[owasp-csrf]: https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html
[owasp-forgot-password]: https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html
[rfc6265-ports]: https://www.rfc-editor.org/rfc/rfc6265#section-8.5
[rfc6265bis-host]: https://datatracker.ietf.org/doc/html/draft-ietf-httpbis-rfc6265bis#section-4.1.3.2
[rfc6265bis-samesite]: https://datatracker.ietf.org/doc/html/draft-ietf-httpbis-rfc6265bis#section-5.6.7.1
[wcag-1-3-5]: https://www.w3.org/TR/WCAG22/#identify-input-purpose
[wcag-2-2-1]: https://www.w3.org/TR/WCAG22/#timing-adjustable
[wcag-3-3-8]: https://www.w3.org/TR/WCAG22/#accessible-authentication-minimum
