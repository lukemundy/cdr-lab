# Mock data recipient: Sign-up

This area covers member sign-up, email address verification, the password rules and the member details.

## Sign-up

- <a id="dr-0300"></a>**DR-0300** The sign-up page asks for the email address and nothing else. ([Judgement: the password is set at the verification](#dr-0351))
- <a id="dr-0301"></a>**DR-0301** The email address field has `type="email"` and `autocomplete="email"`. ([WCAG 2.2, SC 1.3.5][wcag-1-3-5])
- <a id="dr-0303"></a>**DR-0303** The consumer can paste into every field of the sign-up and verification pages, and a password manager can fill every field. ([WCAG 2.2, SC 3.3.8][wcag-3-3-8]; [OWASP ASVS 5.0, 6.2.7][asvs-v6])
- <a id="dr-0304"></a>**DR-0304** The sign-up page shows an example email address on the reserved domain `.test`, for example `name@example.test`. The data recipient does not refuse an email address on any other domain. ([RFC 6761, section 6.2][rfc6761-test]; [Judgement: a demonstration with invented details only](web-app.md#dr-0255))
- <a id="dr-0305"></a>**DR-0305** The data recipient refuses an email address that is not an RFC 5322 `addr-spec` with a domain, or that has more than 254 characters. ([RFC 5322, section 3.4.1][rfc5322-addr-spec]; [RFC 5321, section 4.5.3.1.3][rfc5321-path])
- <a id="dr-0306"></a>**DR-0306** Two email addresses that differ only in upper and lower case are the same address: `Name@Example.test` and `name@example.test` are one address. ([Judgement: one member for each email address, case-insensitive](#dr-0354))
- <a id="dr-0307"></a>**DR-0307** When the email address follows the rules, the sign-up response is identical for every email address in status and body, and the web app shows a page that tells the consumer to check their email. ([OWASP Authentication Cheat Sheet][owasp-authentication]; [Judgement: the time of a response that sends an email](sign-in.md#dr-0456))
- <a id="dr-0308"></a>**DR-0308** When no member has the email address, a sign-up stores a pending sign-up with the email address and sends [the verification email](email.md#dr-0510) to the address. ([Judgement: the password is set at the verification](#dr-0351))
- <a id="dr-0346"></a>**DR-0346** A sign-up stores the pending sign-up before it sends the verification email, so the email's link works even if the consumer closes the page or opens the link before the sign-up response arrives, for example by opening the email at once on a phone. ([the verification email](email.md#dr-0510); [no pending sign-up after a failed send](email.md#dr-0502))
- <a id="dr-0309"></a>**DR-0309** When a member has the email address, a sign-up stores no pending sign-up and sends [the email for an address that has a member](email.md#dr-0511) to the address. ([OWASP Authentication Cheat Sheet][owasp-authentication])
- <a id="dr-0310"></a>**DR-0310** A pending sign-up is not a member and has no password, so the consumer cannot sign in with it. ([Judgement: the password is set at the verification](#dr-0351))
- <a id="dr-0311"></a>**DR-0311** An email address can have more than one pending sign-up, each with its own verification link. ([Judgement: the password is set at the verification](#dr-0351))

## Passwords

- <a id="dr-0302"></a>**DR-0302** Every new password field has `type="password"`, `autocomplete="new-password"` and a control that shows the password as text. ([WCAG 2.2, SC 1.3.5][wcag-1-3-5]; [NIST SP 800-63B-4, section 3.1.1.2][nist-63b-passwords])
- <a id="dr-0312"></a>**DR-0312** A password has 15 to 128 characters. The data recipient normalises the password to NFC and then counts each Unicode code point as one character. ([NIST SP 800-63B-4, section 3.1.1.2][nist-63b-passwords]; [Judgement: a password of 15 characters or more](#dr-0353))
- <a id="dr-0313"></a>**DR-0313** The data recipient accepts every Unicode character in a password, including spaces. Apart from the normalisation, it does not change, truncate or trim a password. ([NIST SP 800-63B-4, section 3.1.1.2][nist-63b-passwords]; [OWASP ASVS 5.0, 6.2.8][asvs-v6])
- <a id="dr-0314"></a>**DR-0314** A password has no composition rule. For example, the data recipient does not require a digit or a symbol. ([NIST SP 800-63B-4, section 3.1.1.2][nist-63b-passwords]; [OWASP ASVS 5.0, 6.2.5][asvs-v6]; [Judgement: a password of 15 characters or more](#dr-0353))
- <a id="dr-0315"></a>**DR-0315** The data recipient refuses a password that matches any of these values, ignoring case. ([NIST SP 800-63B-4, section 3.1.1.2][nist-63b-passwords]; [OWASP ASVS 5.0, 6.2.4 and 6.2.11][asvs-v6]; [Judgement: a blocklist in the data recipient](#dr-0352))
  - a password on the blocklist
  - the brand name, the email address, or the part of the email address before the `@`
  - a password that repeats one character, for example `aaaaaaaaaaaaaaa`
- <a id="dr-0316"></a>**DR-0316** The blocklist holds at least the 10,000 most common passwords of 15 characters or more, taken from a published list whose licence permits distribution, and the data recipient contains the blocklist. ([OWASP ASVS 5.0, 6.2.4][asvs-v6]; [Judgement: a blocklist in the data recipient](#dr-0352))
- <a id="dr-0317"></a>**DR-0317** When the data recipient refuses a password, the field error says why, for example "This password is too common. Choose a different password". ([NIST SP 800-63B-4, section 3.1.1.2][nist-63b-passwords])
- <a id="dr-0318"></a>**DR-0318** The data recipient stores only a hash of each password. The hash is Argon2id with 19 MiB of memory, 2 iterations, 1 degree of parallelism and a random 16-byte salt. ([OWASP Password Storage Cheat Sheet][owasp-password-storage]; [OWASP ASVS 5.0, 11.4.2 and Appendix C][asvs-v11])
- <a id="dr-0319"></a>**DR-0319** A password hash includes its parameters, so changing the parameters does not make earlier hashes unusable. ([OWASP Password Storage Cheat Sheet][owasp-password-storage])

## Verification of the email address

- <a id="dr-0330"></a>**DR-0330** The verification link carries a 256-bit token from a cryptographic random source, in the URL fragment. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password]; [Judgement: a token in the URL fragment and a form on the link's page](#dr-0355))
- <a id="dr-0331"></a>**DR-0331** The data recipient stores only the token's SHA-256 hash. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password])
- <a id="dr-0332"></a>**DR-0332** A verification link is valid for 24 hours after sign-up. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password]; [Judgement: a verification link of 24 hours and a reset link of 30 minutes](#dr-0356))
- <a id="dr-0333"></a>**DR-0333** The verification link's page asks for a new password and applies the password rules. The page sends no request until the consumer submits the form. ([Judgement: the password is set at the verification](#dr-0351); [Judgement: a token in the URL fragment and a form on the link's page](#dr-0355))
- <a id="dr-0334"></a>**DR-0334** When the consumer submits a valid link with a password that follows the rules and no member has the email address, the data recipient creates a member with that email address and password. ([Judgement: the password is set at the verification](#dr-0351))
- <a id="dr-0335"></a>**DR-0335** When a link creates a member, every other pending sign-up for the email address ends and its link becomes invalid. ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password])
- <a id="dr-0336"></a>**DR-0336** After the member is created, the web app shows the sign-in page with a message that the email address is verified. The verification starts no session. ([Judgement: a token in the URL fragment and a form on the link's page](#dr-0355))
- <a id="dr-0337"></a>**DR-0337** When a link is invalid, expired or already used, the page says that the link does not work and that the consumer can sign up again or sign in. The data recipient gives the same response in all three cases. ([OWASP ASVS 5.0, 6.3.8][asvs-v6])
- <a id="dr-0338"></a>**DR-0338** A pending sign-up ends 24 hours after sign-up, and the data recipient deletes each pending sign-up within 24 hours after it ends. ([Privacy Act 1988][privacy-act], APP 11.2)

## Member details

- <a id="dr-0320"></a>**DR-0320** The member details page asks for these details and nothing else. ([Judgement: member details as a finance app asks for them](#dr-0350))
  - the given names and the family name
  - the date of birth
  - the mobile number
  - the residential address: the unit (optional), the street number, the street name, the suburb, the state and the postcode
- <a id="dr-0321"></a>**DR-0321** Until the member provides the member details, every page that needs a session shows the member details page. ([Judgement: member details as a finance app asks for them](#dr-0350))
- <a id="dr-0322"></a>**DR-0322** The member can correct the member details on the member details page, under the same rules. ([Privacy Act 1988][privacy-act], APP 13)
- <a id="dr-0323"></a>**DR-0323** The member details page has a collection notice before the fields. It says who collects the details, why, what happens if the member does not provide them, and where the privacy policy is. ([Privacy Act 1988][privacy-act], APP 5.2)
- <a id="dr-0324"></a>**DR-0324** The given names and the family name each have 1 to 200 characters, are not only white space and contain no control character. The data recipient accepts every other Unicode character. ([W3C: Personal names around the world][w3c-names]; [Judgement: lengths that hold each real value](#dr-0361))
- <a id="dr-0325"></a>**DR-0325** The page has an option "I have only one name". When the member selects it, the page hides the family name field and the family name is empty. ([W3C: Personal names around the world][w3c-names]; [Judgement: no forced family name](#dr-0358))
- <a id="dr-0326"></a>**DR-0326** The member is 18 years old or older on the date of the request in the time zone `Australia/Sydney`. When the member is younger, the data recipient refuses the details with an error on the date of birth. ([Judgement: members of 18 or older](#dr-0362); [Judgement: age on the date in Sydney](#dr-0357))
- <a id="dr-0327"></a>**DR-0327** A member born on 29 February has their birthday on 1 March in a year that is not a leap year. ([Judgement: age on the date in Sydney](#dr-0357))
- <a id="dr-0328"></a>**DR-0328** The data recipient refuses a date of birth in the future or before 1 January 1900. ([Judgement: age on the date in Sydney](#dr-0357))
- <a id="dr-0329"></a>**DR-0329** The mobile number is an Australian mobile number in one of these forms, with or without spaces. The data recipient stores it in E.164 form, for example `+61412345678`. ([Telecommunications Numbering Plan 2025][numbering-plan]; [ITU-T E.164][itu-e164])
  - 10 digits that start with `04`
  - `+61` and 9 digits that start with `4`
- <a id="dr-0339"></a>**DR-0339** The unit has at most 20 characters, the street number has 1 to 20 characters, and the street name and suburb each have 1 to 100 characters. ([Judgement: lengths that hold each real value](#dr-0361))
- <a id="dr-0340"></a>**DR-0340** The state is one of `ACT`, `NSW`, `NT`, `QLD`, `SA`, `TAS`, `VIC` and `WA`, and the postcode has 4 digits. ([Australia Post: addressing guidelines][auspost-addressing])
- <a id="dr-0341"></a>**DR-0341** The data recipient refuses a residential address whose street number or street name starts with "PO Box", "GPO Box", "Locked Bag" or "Private Bag", ignoring case. ([Judgement: no postal delivery address as the residential address](#dr-0363))
- <a id="dr-0342"></a>**DR-0342** When the postcode's first digit is not one of the state's first digits in the table below, the page shows a warning on the postcode, and the member can still save the details. ([Judgement: a warning, not a refusal, for the postcode](#dr-0359))

  | State | First digits |
  |---|---|
  | `ACT` | 0, 2 |
  | `NSW` | 1, 2, 3, 4 |
  | `NT` | 0 |
  | `QLD` | 4, 9 |
  | `SA` | 5 |
  | `TAS` | 7 |
  | `VIC` | 3, 8 |
  | `WA` | 6 |

- <a id="dr-0343"></a>**DR-0343** Every member details field has the `autocomplete` token for its purpose, except the street number, because HTML has no token for it. ([WCAG 2.2, SC 1.3.5][wcag-1-3-5]; [HTML: Autofill][html-autofill])

  | Field | Token |
  |---|---|
  | Given names | `given-name` |
  | Family name | `family-name` |
  | Date of birth | `bday` |
  | Mobile number | `tel` |
  | Unit | `address-line2` |
  | Street name | `address-line1` |
  | Suburb | `address-level2` |
  | State | `address-level1` |
  | Postcode | `postal-code` |

- <a id="dr-0344"></a>**DR-0344** When the data recipient refuses a form value, the page shows the error on its field and in an error summary. ([WCAG 2.2, SC 3.3.1][wcag-3-3-1])

## Storage

- <a id="dr-0345"></a>**DR-0345** The data recipient stores members, pending sign-ups and member details as rows that it can change and delete, and records no event for them. ([Judgement: members in tables, not in events](#dr-0360))

## Judgements

### <a id="dr-0350"></a>DR-0350 Member details as a finance app asks for them

- Kind: choice
- Basis: Step 3.3. APP 3.2 permits collection that is reasonably necessary for one of the entity's functions ([Privacy Act 1988][privacy-act]). A consumer finance app usually asks for these details after sign-up.
- Reason: The data recipient is a realistic demonstration and a reference implementation, so it asks for the details that a real app asks for. The lab collects invented details only, and only from a person who controls the email address.

### <a id="dr-0351"></a>DR-0351 The password is set at the verification

- Kind: choice
- Basis: Step 3.2. A sign-up must not reveal which addresses belong to a member ([OWASP Authentication Cheat Sheet][owasp-authentication]). A membership that another person creates for an address before its owner does is a known attack.
- Reason: When the consumer sets the password on the link's page, only the person who reads the email can create a member, and only with their own password. A pending sign-up without a password gives anyone else nothing to use. The sign-up also calculates no hash, so its timing does not depend on the address.

### <a id="dr-0352"></a>DR-0352 A blocklist in the data recipient

- Kind: choice
- Basis: Step 3.2. NIST and ASVS require a blocklist of common passwords ([NIST SP 800-63B-4, section 3.1.1.2][nist-63b-passwords]; [OWASP ASVS 5.0, 6.2.4][asvs-v6]). The lab cannot rely on an external service in every deployment.
- Reason: A list in the binary works in every deployment and in CI without a network call. The length rule already refuses a shorter common password, so the list holds only passwords of 15 characters or more.

### <a id="dr-0353"></a>DR-0353 A password of 15 characters or more

- Kind: conflict
- Basis: Step 3.2. Schedule 2, clause 2.2, control (h) of the [CDR Rules][cdr-rules] names password complexity, account lockout, password history and password ageing. NIST requires at least 15 characters for a password that is the only factor, and forbids composition rules and periodic changes ([NIST SP 800-63B-4, section 3.1.1.2][nist-63b-passwords]).
- Reason: In our interpretation, control (h) concerns the users of the CDR data environment: the data recipient's staff, not its consumers. For consumers, we follow NIST and ASVS, including for lockout and history, because they are newer and more specific.

### <a id="dr-0354"></a>DR-0354 One member for each email address, case-insensitive

- Kind: choice
- Basis: Step 3.2. RFC 5321 permits a case-sensitive local part, but says that a receiver must not depend on it ([RFC 5321, section 2.4][rfc5321-case]).
- Reason: Almost no mail system has two mailboxes that differ only in case, and a consumer who types a capital letter must still find their membership.

### <a id="dr-0355"></a>DR-0355 A token in the URL fragment and a form on the link's page

- Kind: choice
- Basis: Step 3.2. A browser does not send a URL's fragment to the server ([RFC 3986, section 3.5][rfc3986-fragment]). Mail systems can open every link in an email to check it.
- Reason: The token then appears in no log or trace of the page request. A mail system that checks a link loads the page but does not use the token.

### <a id="dr-0356"></a>DR-0356 A verification link of 24 hours and a reset link of 30 minutes

- Kind: choice
- Basis: Step 3.2. OWASP requires that a reset token expires ([OWASP Forgot Password Cheat Sheet][owasp-forgot-password]) but sets no time.
- Reason: A new member can open the verification email later on the same day. A reset link gives access to the membership, so its lifetime is short.

### <a id="dr-0357"></a>DR-0357 Age on the date in Sydney

- Kind: choice
- Basis: Step 3.3. No source names a time zone for a consumer's age.
- Reason: A date of birth is a date, not a time, so the data recipient compares two dates. One fixed Australian time zone produces the same result on every server.

### <a id="dr-0358"></a>DR-0358 No forced family name

- Kind: choice
- Basis: Step 3.2. The W3C says that a form must not require a family name ([W3C: Personal names around the world][w3c-names]).
- Reason: Some people have only one name, and a form that forces a family name makes them type an invented one.

### <a id="dr-0359"></a>DR-0359 A warning, not a refusal, for the postcode

- Kind: choice
- Basis: Step 3.3. Some postcodes cover places on both sides of a state border, for example a postcode for a town on the New South Wales and Victoria border.
- Reason: A strict check would refuse some real addresses, while a warning still helps a member who made a mistake.

### <a id="dr-0360"></a>DR-0360 Members in tables, not in events

- Kind: choice
- Basis: Step 3.3. The services use event sourcing for participant state ([ADR 0003][adr-0003]). A member must be able to correct personal information (APP 13 of the [Privacy Act 1988][privacy-act]), and the data recipient must destroy personal information that it no longer needs (APP 11.2). An event cannot change.
- Reason: A member is consumer data, not participant state. Rows can change and be deleted, and no rule requires a history of the member details.

### <a id="dr-0361"></a>DR-0361 Lengths that hold each real value

- Kind: choice
- Basis: Step 3.3. No source sets a maximum length for a name or an address field. The W3C says that a form must not impose short length limits on names ([W3C: Personal names around the world][w3c-names]).
- Reason: The limits are much larger than any real value, and they cap the size of a request.

### <a id="dr-0362"></a>DR-0362 Members of 18 or older

- Kind: choice
- Basis: Step 3.3. Only an individual aged 18 or older is an eligible CDR consumer of a data holder ([CDR Rules][cdr-rules], rule 1.10B(1)(a)(i)). No rule requires the data recipient to check the age.
- Reason: A younger member can connect no bank, so a membership serves no purpose for them. A check at the member details tells them before they continue.

### <a id="dr-0363"></a>DR-0363 No postal delivery address as the residential address

- Kind: choice
- Basis: Step 3.3. A PO Box, a GPO Box, a Locked Bag and a Private Bag are postal delivery addresses ([Australia Post: addressing guidelines][auspost-addressing]), not places where a person lives.
- Reason: The field asks for the residential address, so a postal delivery address is a mistake, and a refusal with a plain-language error tells the member at once.

[adr-0003]: ../../../docs/adr/0003-event-sourcing.md
[asvs-v6]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x15-V6-Authentication.md
[asvs-v11]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x20-V11-Cryptography.md
[auspost-addressing]: https://auspost.com.au/business/marketing-and-communications/access-data-and-insights/address-data/addressing-guidelines
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[html-autofill]: https://html.spec.whatwg.org/multipage/form-control-infrastructure.html#autofill
[itu-e164]: https://www.itu.int/rec/T-REC-E.164
[nist-63b-passwords]: https://pages.nist.gov/800-63-4/sp800-63b/authenticators/#passwordver
[numbering-plan]: https://www.legislation.gov.au/F2025L00409/latest/text
[owasp-authentication]: https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html
[owasp-forgot-password]: https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html
[owasp-password-storage]: https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html
[privacy-act]: https://www.legislation.gov.au/C2004A03712/latest/text
[rfc3986-fragment]: https://www.rfc-editor.org/rfc/rfc3986#section-3.5
[rfc5321-case]: https://www.rfc-editor.org/rfc/rfc5321#section-2.4
[rfc5321-path]: https://www.rfc-editor.org/rfc/rfc5321#section-4.5.3.1.3
[rfc5322-addr-spec]: https://www.rfc-editor.org/rfc/rfc5322#section-3.4.1
[rfc6761-test]: https://www.rfc-editor.org/rfc/rfc6761#section-6.2
[w3c-names]: https://www.w3.org/International/questions/qa-personal-names
[wcag-1-3-5]: https://www.w3.org/TR/WCAG22/#identify-input-purpose
[wcag-3-3-1]: https://www.w3.org/TR/WCAG22/#error-identification
[wcag-3-3-8]: https://www.w3.org/TR/WCAG22/#accessible-authentication-minimum
