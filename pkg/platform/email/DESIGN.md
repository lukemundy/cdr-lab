# Email library

The email library sends a lab service's email through an SMTP server. The email has a plain text part, an HTML part and the brand's logo. The data holder and the data recipient use it. Each service supplies its emails' content, the HTML part and the colours.

## Context

```mermaid
flowchart LR
  service["Lab service<br>[External system]"]
  library["Email library<br>[System]"]
  mail["SMTP server<br>[External system]"]

  service -- "Supplies the recipient, subject, text and HTML<br>Go calls" --> library
  library -- "Sends the email<br>SMTP" --> mail

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class library system
  class service,mail external
```

## Library specifications

None.

## Goals

- One email format for every lab service that sends a branded email.
- One pair of mail settings for every lab service, with an error at start-up when a setting is invalid.

## Non-goals

- An email's content, HTML and colours. Each service's specification covers them.
- TLS and authentication to the SMTP server ([production gaps](../../../docs/production-gaps.md)).

## Settings

- <a id="mail-0008"></a>**MAIL-0008** The setting `SMTP_ADDRESS` holds the SMTP server's host and port, and the setting `MAIL_FROM` holds the sender address. Both are required and have no default. ([RFC 5321][rfc5321]; [Judgement: the brand name as the sender name](#mail-0020))
- <a id="mail-0003"></a>**MAIL-0003** When `MAIL_FROM` contains a display name, the service does not start, and the error names the setting. For example, the value `Wattle Bank <no-reply@wattlebank.test>` stops the start. ([Judgement: the brand name as the sender name](#mail-0020))

## Format

- <a id="mail-0001"></a>**MAIL-0001** The `From` header uses the brand name as its display name and the address in `MAIL_FROM` as its address. ([RFC 5322, section 3.4][rfc5322-3-4]; [Judgement: the brand name as the sender name](#mail-0020))
- <a id="mail-0002"></a>**MAIL-0002** The `From` header is one valid header line for every brand name that the brand directory permits, including a name with special characters or non-ASCII characters. ([RFC 5322, section 3.4][rfc5322-3-4]; [RFC 2047, section 5][rfc2047-5]; [no control character in the brand name](../branddir/DESIGN.md#brand-0007))
- <a id="mail-0004"></a>**MAIL-0004** An email has a plain text part and an HTML part in a `multipart/alternative` body, with the plain text part first. ([RFC 2046, section 5.1.4][rfc2046-5-1-4]; [Judgement: a multipart email with quoted-printable parts](#mail-0021))
- <a id="mail-0005"></a>**MAIL-0005** The HTML part and the logo are in a `multipart/related` body, and the HTML part refers to the logo with a `cid:` URL. ([RFC 2387][rfc2387]; [RFC 2392][rfc2392]; [the PNG logo for an email](../branddir/DESIGN.md#brand-0003))
- <a id="mail-0006"></a>**MAIL-0006** No line of the message is longer than 998 characters. ([RFC 5322, section 2.1.1][rfc5322-2-1-1])
- <a id="mail-0007"></a>**MAIL-0007** The plain text part and the HTML part use the transfer encoding `quoted-printable`. ([RFC 5322, section 2.1.1][rfc5322-2-1-1]; [Judgement: a multipart email with quoted-printable parts](#mail-0021))

## Judgements

### <a id="mail-0020"></a>MAIL-0020 The brand name as the sender name

- Kind: choice
- Basis: Step 3.3. No source defines the sender of a lab service's email.
- Reason: The consumer sees which brand sent the email. The brand directory stays the only source of the name, and a display name in the setting could disagree with it. An error at start-up is better than an error at the first email.

### <a id="mail-0021"></a>MAIL-0021 A multipart email with quoted-printable parts

- Kind: choice
- Basis: Step 3.2. The best part of a `multipart/alternative` body comes last ([RFC 2046, section 5.1.4][rfc2046-5-1-4]). A message line has 998 characters or fewer ([RFC 5322, section 2.1.1][rfc5322-2-1-1]).
- Reason: A client that cannot show HTML shows the text part. Quoted-printable keeps each line of a generated part within the 998-character limit.

## Withdrawn

None.

[rfc2046-5-1-4]: https://www.rfc-editor.org/rfc/rfc2046#section-5.1.4
[rfc2047-5]: https://www.rfc-editor.org/rfc/rfc2047#section-5
[rfc2387]: https://www.rfc-editor.org/rfc/rfc2387
[rfc2392]: https://www.rfc-editor.org/rfc/rfc2392
[rfc5321]: https://www.rfc-editor.org/rfc/rfc5321
[rfc5322-2-1-1]: https://www.rfc-editor.org/rfc/rfc5322#section-2.1.1
[rfc5322-3-4]: https://www.rfc-editor.org/rfc/rfc5322#section-3.4
