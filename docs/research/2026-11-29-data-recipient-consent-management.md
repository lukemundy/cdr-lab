# Data recipient: consent management research

- Research date: 2026-11-29
- Applies to: CDS 1.36.0, DSB CX Guidelines (web pages on the research date), CDR Rules Compilation No. 10 (F2025C00572), Competition and Consumer Act 2010 Part IVD Compilation No. 167 (C2026C00405), FAPI 1.0 Advanced, RFC 6750
- File and line references are to the repository on the research date.
- Purpose: the facts for the four milestones of the project "A consumer can see and stop what they share with the mock data recipient" (P-CDR-14): (1) the dashboard and the withdrawal, (2) the end of an arrangement from the bank or at expiry, (3) the CDR receipts and the notifications, (4) the copy of the records. The project open question: did the ACCC approve a form under rule 9.5(3) and (4)? The requirements PR of each milestone resolves the decisions in section 7.
- Related notes: [Data recipient: connect a bank](2026-11-29-data-recipient-connect-a-bank.md), [Data recipient: more banks and the brand `basalt`](2026-11-29-data-recipient-more-banks-and-basalt.md), [Data holder: the end of data sharing](2026-10-16-data-holder-end-of-sharing.md), [Online bank: consumer dashboard](2026-11-02-online-bank-consumer-dashboard.md). This note adds the data recipient side of the end of a consent.

Check the sources again before you depend on a fact.

## Legend

- **Fact**: a source or the code says it. Each fact has a citation.
- **Analysis**, **Option** and **Recommendation**: our interpretation for the requirements step. They are not facts and not legal advice.

## Primary sources

| ID | Source | URL |
|---|---|---|
| S1 | CDS 1.36.0 source, git tag `v1.36.0`, `slate/source/includes/`: `security/endpoints/_cdr_arrangement_revocation.md`, `security/_client_authentication.md`, `security/_participant_statuses.md.erb`, `cx_standards/dashboards.md`, `cx_standards/withdrawals.md`, `cx_standards/notifications.md`, `standards/_errors.md`, `standards/_response-codes.md`, `standards/_versioning.md`, `endpoint-version-schedule/includes/_data-recipients.md` | https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/ |
| S2 | CDS 1.36.0 Register OpenAPI, pinned in `conformance/register/spec/cds_register.json`: schema `RegisterDataHolderAuth` | https://github.com/ConsumerDataStandardsAustralia/standards |
| S3 | CDR Rules: rules 1.14, 1.18, 4.3, 4.13, 4.14, 4.16, 4.18, 4.18A, 4.18AA, 4.18B, 4.19, 4.20, 7.2, 7.4, 7.12, 7.13, 9.3, 9.5 | https://www.legislation.gov.au/F2020L00094/latest/text |
| S4 | Competition and Consumer Act 2010, section 56EO | https://www.legislation.gov.au/C2004A00109/latest/text |
| S5 | DSB CX Guidelines: Consent management (data recipient): collection and use consents, and withdrawal; Notifications: CDR receipts, and 90-day notifications | https://cx.dsb.gov.au/consent-management/consent-management-data-recipient |
| S6 | FAPI 1.0 Advanced (Part 2), section 8.6 | https://openid.net/specs/openid-financial-api-part-2-1_0.html |
| S7 | RFC 6750, section 3.1 | https://www.rfc-editor.org/rfc/rfc6750#section-3.1 |
| S8 | ACCC: reporting forms for rule 9.4 | https://www.accc.gov.au/by-industry/banking-and-finance/the-consumer-data-right/consumer-data-right-cdr/reporting-forms-rule-94 |

The OAIC Privacy Safeguard Guidelines (chapter 12) and the CDR Support portal refused the automated requests (HTTP 403). The forms page of `cdr.gov.au` did not answer in 60 seconds. This note does not use them.

## 1. What the repository has now

### Facts: the data recipient

- The domain has six consent events: `ConsentGiven`, `AuthorisationGranted`, `AuthorisationNotGranted`, `ConsentExpired`, `ConsentReplaced` and `ConsentDataDeleted`, and two collection events (`services/datarecipient/internal/domain/consent.go:166-209`). No event records a withdrawal or a notice from a bank.
- `ConsentEnds` (`services/datarecipient/internal/app/consentends.go`) has three functions. A River job runs them each 5 minutes (`services/datarecipient/internal/adapter/consentjobs/consentjobs.go:19`):
  - `ExpireFlows` ends a flow with no authorisation after 30 minutes ([DR-0837](../../services/datarecipient/design/consent.md#dr-0837)).
  - `ExpireConsents` records `ConsentExpired` at the end of the sharing period, deletes the collected data and the tokens, and records `ConsentDataDeleted`. It does not revoke the arrangement ([DR-0835](../../services/datarecipient/design/consent.md#dr-0835), [DR-0836](../../services/datarecipient/design/consent.md#dr-0836)).
  - `EndReplacements` records `ConsentReplaced`, calls `cdrclient.RevokeArrangement`, and then deletes the data and the tokens. A 422 from the bank is a success. After a failure, the job tries again at each run for 1 hour, and then deletes with no revocation ([DR-0920](../../services/datarecipient/design/authorisation.md#dr-0920), [DR-0922](../../services/datarecipient/design/authorisation.md#dr-0922), `consentends.go:131-206`).
- `pkg/cdrclient` revokes an arrangement with `POST` to the `cdr_arrangement_revocation_endpoint` of the bank, with a client assertion and `cdr_arrangement_id` in the form. It gives 204 as a success, 422 as `ErrArrangementNotValid`, and each other status as an error ([CDRC-0088](../../pkg/cdrclient/DESIGN.md#cdrc-0088), [CDRC-0089](../../pkg/cdrclient/DESIGN.md#cdrc-0089), `pkg/cdrclient/revocation.go:19`).
- `pkg/cdrclient` does not verify a self-signed JWT of a data holder. Its specification makes this a non-goal: "The specification of the service that serves the CDR Arrangement Revocation endpoint gives it." (`pkg/cdrclient/DESIGN.md:42`)
- `cdrclient.DataHolderBrand` has no `authDetails` field, so the data recipient does not know the `jwksEndpoint` of a bank now (`pkg/cdrclient/register.go:28-35`). The client gets the brands of all industries (`/cdr-register/v1/all/data-holders/brands`, `register.go:21`).
- The public listener serves only the JWKS and the sector identifier document ([DR-0704](../../services/datarecipient/design/participation.md#dr-0704)). A notice from a bank gets 404 now ([DR-0751](../../services/datarecipient/design/participation.md#dr-0751)).
- When the token endpoint gives `invalid_grant`, or a resource call gives 403 `RevokedConsent`, the connection "needs attention" ([DR-1020](../../services/datarecipient/design/data-collection.md#dr-1020), [DR-1053](../../services/datarecipient/design/data-collection.md#dr-1053)).
- The `cdr_arrangement_id` is in the event `AuthorisationGranted` and in the table `connection_tokens`. The deletion removes the row of `connection_tokens` (`services/datarecipient/internal/migrations/00010_create_consents.sql`).
- The `events` table has `recorded_at` with the default `now()` of the database, and the application role cannot update or delete an event (`services/datarecipient/internal/migrations/00009_create_events.sql`). An event that records a fact at a different time also has the time of the fact ([DR-0830](../../services/datarecipient/design/consent.md#dr-0830)).
- The data recipient has no dashboard, no withdrawal, no CDR receipt and no 90-day notification ([non-goals](../../services/datarecipient/design/README.md#non-goals), [DR-0854](../../services/datarecipient/design/consent.md#dr-0854), [DR-0857](../../services/datarecipient/design/consent.md#dr-0857)). It has no election to delete ([DR-0853](../../services/datarecipient/design/consent.md#dr-0853)) and no terms of service ([DR-0652](../../services/datarecipient/design/deployment.md#dr-0652)).

### Facts: the data holder

- A bank sends a notice for a withdrawal on its dashboard or by the operator, and for the close of the last open account. It sends no notice for the end of the sharing period, a revocation by the software product, a deleted registration or a software product that is REMOVED ([DH-0900](../../services/dataholder/design/end-of-an-arrangement.md#dh-0900)).
- The notice is a `POST` to `<recipient_base_uri>/arrangements/revoke` with TLS. It has a bearer JWT and a form with only `cdr_arrangement_jwt`. The bank signs both with PS256 and a key of its JWKS. `iss` and `sub` are the brand ID, `aud` is the URL of the endpoint, and `exp` is 5 minutes after `iat`. Each JWT has its own `jti` ([DH-0925](../../services/dataholder/design/end-of-an-arrangement.md#dh-0925) to [DH-0932](../../services/dataholder/design/end-of-an-arrangement.md#dh-0932)). The request has no `x-v` (`services/dataholder/internal/adapter/recipientnotice/recipientnotice.go:76-84`).
- The notice is complete at 204 or 422. The bank tries again after a 5xx, a timeout of 10 seconds or no connection, 3 attempts at most. Each other status fails with no new attempt ([DH-0933](../../services/dataholder/design/end-of-an-arrangement.md#dh-0933) to [DH-0936](../../services/dataholder/design/end-of-an-arrangement.md#dh-0936)).
- The bank revokes the tokens of an arrangement when it ends ([DH-0908](../../services/dataholder/design/end-of-an-arrangement.md#dh-0908)).
- The brand of each preset bank on the Register has a `jwksEndpoint`, for example `https://wattle-bank:8081/jwks` (`services/register/seed/example.json:25`). The Register gives it as `authDetails` with `registerUType` `SIGNED-JWT` (`services/register/internal/adapter/httpapi/dataholderbrands.go:72`).

## 2. Milestone 1: the dashboard and the withdrawal

### Facts: the dashboard

- Rule 1.14(1): the accredited person gives each consumer an online service that "(a) can be used by the CDR consumer to manage: (i) such requests; and (ii) associated consents", "(b) contains the details of each consent specified in subrule (3) and the information specified in subrule (3A)", "(c) allows the CDR consumer, at any time, to withdraw a current consent", "(d) as part of the process of withdrawing a consent, displays a message, in accordance with the data standards, about the consequences of proceeding with withdrawing a consent", "(e) allows the CDR consumer to elect that redundant data be deleted", "(f) is simple and straightforward to use" and "(g) is prominently displayed and readily accessible". It is a civil penalty provision. (S3)
- Rule 1.14(3) gives the details "for each consent" (S3):

  | Item | Words of the rule | Current consent | Ended consent |
  |---|---|---|---|
  | (a) | "details of the CDR data to which the consent relates" | Yes | Yes |
  | (b) | "for a use consent―details of the specific use or uses" | Yes | Yes |
  | (c) | "when the CDR consumer gave the consent" | Yes | Yes |
  | (d) | whether the consent applies "(i) on a single occasion; or (ii) over a period of time" | Yes | Yes |
  | (e) | for a collection consent over a period: "(i) what that period is; and (ii) how often data has been, and is expected to be, collected" | Yes | Yes |
  | (f) | "if the consent is current—when it is scheduled to expire" | Yes | No |
  | (g) | "if the consent is not current—when it expired" | No | Yes |
  | (h) | "information relating to CDR data that was collected or disclosed pursuant to the consent (see rules 7.4 and 7.9)" | Yes | Yes |
  | (i) | "details of each amendment (if any)" | No amendment | No amendment |

  Items (ea), (eb) and (ha) are for insights, business consumers and sponsors. They do not apply to the brand.
- Rule 1.14(3A): the dashboard also has "(a) a statement that the CDR consumer is entitled to request further records in accordance with rule 9.5; and (b) information about how to make such a request." (S3)
- Rule 7.4(1): the dashboard shows "(a) what CDR data was collected; and (b) when the CDR data was collected; and (c) the CDR participant" from which it was collected, "as soon as practicable" (S3).
- Rule 4.19(1): "An accredited person must update a CDR consumer’s consumer dashboard as soon as practicable after the information required to be contained on the dashboard changes." (S3)
- The CDS Dashboard Standards have rules for data holder dashboards only. CDS 1.36.0 has no standard for a data recipient dashboard (S1, `cx_standards/dashboards.md`).
- The DSB CX Guidelines list the items of rule 1.14 and rule 7.4 as MUST items for a data recipient dashboard. They say that the items of rule 1.14(3) apply also to a consent that is not current. They give these MAY items, among others: a status such as "active", "cancelled" or "expired" (4CM1.00.24), the accounts from which the brand collects (4CM1.00.26), a download of a record of the arrangement and of the receipts (4CM1.00.27), the date range and frequency of collection (4CM1.00.32), the terms "Granted", "Expire" and "Sharing period" (4CM1.00.33), deletion information (4CM1.00.40) and the CDR receipt on the dashboard (4CM1.00.44). (S5, collection and use consents)

### Facts: the withdrawal

- Rule 4.13(1): the consumer "may withdraw the consent at any time: (a) by using the accredited person’s consumer dashboard; or (b) by using a simple alternative method of communication to be made available by the accredited person for that purpose." Rule 4.13(2): for (b), "within 2 business days after receiving the communication". (S3)
- Rule 4.14(1)(b): a consent withdrawn on the dashboard expires "when the consent was withdrawn" (S3).
- Rule 4.3(4): the request "ceases to be ***valid*** if the collection consent is withdrawn" (S3).
- Rule 4.18AA(2)(a): when a collection consent "expires for any reason" and the request "has not been completely resolved", the accredited person must notify "the data holder, in accordance with the data standards, that the consent has expired". It is a civil penalty provision. (S3)
- Rule 4.18B applies to an AP disclosure consent and a request "on behalf of a CDR representative". It does not apply to the brand. The notice to the data holder is rule 4.18AA, not rule 4.18B. (S3)
- The CDS: "Data Recipient Software Products **MUST** use the Data Holder's CDR Arrangement Revocation endpoint with a valid _cdr_arrangement_id_ to notify the Data Holder when consent is withdrawn or otherwise expires", except when "The withdrawal was initiated via the Data Holder", at "its natural expiry time", or at a change of a status on the Register (S1, CDR Arrangement Revocation endpoint, Revoking consent).
- The CDS Withdrawal Standards have two rules for a data recipient. The election to delete in the withdrawal applies only "If a Data Recipient does not have a general policy to delete redundant data". The other rule is for a disclosure consent. Neither applies to the brand ([DR-0853](../../services/datarecipient/design/consent.md#dr-0853)). Thus no standard gives the words of the message of rule 1.14(1)(d). (S1, `cx_standards/withdrawals.md`)
- Rule 7.2(4)(a): the CDR policy has "a statement indicating the consequences to the CDR consumer if they withdraw a consent to collect and use CDR data" (S3).
- The DSB CX Guidelines for a withdrawal at a data recipient: the three steps are to find the arrangement, to review the consequences and confirm, and to get a message of success. MUST items: rule 4.13(1)(a), rule 4.14, the message of rule 1.14(1)(d), rule 4.19, the record of rule 9.3(2)(b), the receipt of rule 4.18(c) in writing and not through the dashboard, and the notice of rule 4.18AA(2)(a). MAY items: "positive friction" (4CM2.00.13), how and when redundant data is handled (4CM2.00.15), a message of success (4CM2.00.14), and a record of "how the withdrawal was requested by the consumer" (4CM2.00.18). (S5, withdrawal)

### Analysis: a use consent and a collection consent

- The brand asks for both consents on one page, with one period ([DR-0850](../../services/datarecipient/design/consent.md#dr-0850), [DR-0834](../../services/datarecipient/design/consent.md#dr-0834)).
- A withdrawal of the collection consent only stops the collection. The data recipient keeps the data for the current use consent, and must then send the notice of rule 4.18A (section 4).
- A withdrawal of the use consent only leaves a collection with no permitted use. Rule 1.8 then makes the collection consent of no value.
- A withdrawal of both consents makes the collected data redundant data (section 3).

### Options: the withdrawal action

| Option | What the member does | Cost |
|---|---|---|
| A. One action that withdraws each current consent of the connection | "Stop sharing and delete" | Smallest. One receipt, one message, one revocation, one deletion. |
| B. Two actions: stop the collection, and withdraw the use | "Stop collecting" and "Delete my data" | Two states for each connection, a 4.18A notice after a stop, and two receipts. |

### Analysis: what a withdrawal on the dashboard does

In this sequence, with Option A:

1. The web app shows the message of rule 1.14(1)(d) and asks for a confirmation. Suggested text: the brand stops the collection from the bank, deletes the accounts, balances and transactions of the connection, and tells the bank.
2. The data recipient records the withdrawal of both consents (rule 9.3(2)(b)). The consents expire at that time (rule 4.14(1)(b)). No collection run starts after it.
3. The data recipient calls the CDR Arrangement Revocation endpoint of the bank (rule 4.18AA(2)(a)). A 422 is a success, as for a replacement ([DR-0920](../../services/datarecipient/design/authorisation.md#dr-0920)).
4. The data recipient deletes the collected data and the tokens with the CDR data deletion process, and records the deletion (rule 1.18, rule 7.13).
5. The data recipient sends the CDR receipt (rule 4.18(c), milestone 3).
6. The dashboard shows the consent as withdrawn, with the time (rule 1.14(3)(g), rule 4.19).

- When the bank does not answer, the pattern of [DR-0922](../../services/datarecipient/design/authorisation.md#dr-0922) applies: the data recipient keeps the tokens and tries again for 1 hour, and then deletes with no revocation.
- A call to the bank in the request of the member, and the job only after a failure, lets a test see the end at the bank at once. A call only from the job adds up to 5 minutes.
- The domain needs a new event type, for example `ConsentWithdrawn` with the method (ADR 0021). The method `DASHBOARD` meets the DSB MAY item 4CM2.00.18.

### Analysis: the replacement is a withdrawal

- Rule 4.14 has no "replaced" end. The member asks for the replacement with an action in the web app ([DR-0921](../../services/datarecipient/design/authorisation.md#dr-0921)). In our interpretation, the old consent ends by a withdrawal on the dashboard (rule 4.13(1)(a)), so rule 4.18(c) gives a receipt and rule 1.14(1)(d) gives a message before the action.
- `ConsentReplaced` can stay as the event, because it records one fact: the member replaced the connection.

### Analysis: the simple alternative method of rule 4.13(1)(b)

- The brand must make an alternative method available, and the receipt must give instructions "including by using a simple alternative method of communication" (S1, CDR Receipts: Content).
- The data recipient has no operator interface ([non-goals](../../services/datarecipient/design/README.md#non-goals)). Thus no person or process can act on a request by the alternative method in the lab.
- The smallest change: the CDR policy and each receipt give an email address of the brand for a withdrawal. The lab sends the email to the mail sink, and nobody acts on it. This meets the test of `docs/production-gaps.md`: production needs a process that gives effect to the withdrawal within 2 business days.

### Recommendations

- A dashboard page "Your connections" (or "Sharing"), with a link in the header of each signed-in page (rule 1.14(1)(g)). It has two lists: current consents, and ended consents, the newest first. The home page keeps its connections and accounts.
- For each consent, the items of the table of rule 1.14(3): the bank, the data clusters with the CDS language, the use, the time of the consent, "over a period of time", the sharing period, "one time each day, and when you ask", the expiry date or the end date with the reason, and the collection runs with their time and their data clusters (rule 7.4). The statement of rule 1.14(3A) with a link to the copy of the records (milestone 4). Until milestone 4, the statement says that the member asks by email (an interim requirement).
- Each consent that the member gave, also a consent with no authorisation, shows in the ended list with the reason "the bank did not complete the connection". Rule 1.14(3) says "for each consent".
- Option A: one withdrawal action for both consents. The steps above, with a call to the bank in the request and the job after a failure.
- A judgement for the message of rule 1.14(1)(d): no CDS standard gives the words for this brand.
- The replacement is a withdrawal on the dashboard: a message before the action, and a receipt in milestone 3.
- The alternative method: an email address of the brand in the CDR policy and in each receipt, and a new entry in `docs/production-gaps.md`. A decision of the repository owner.
- The CDR policy gets the statement of rule 7.2(4)(a).

## 3. Milestone 2: the end from the bank or at expiry

### Facts: the CDR Arrangement Revocation endpoint of a data recipient

- Path: "`<RecipientBaseUri>/arrangements/revoke` where `<RecipientBaseUri>` is registered with the CDR Register". Method `POST`. "TLS for Data Recipient Software Products". "Bearer Token Required: Yes (for Data Recipient Software Products verifying Data Holders)". (S1, CDR Arrangement Revocation endpoint)
- Body: `application/x-www-form-urlencoded`. "Data Recipients **MUST** support the 'CDR Arrangement JWT' method": `cdr_arrangement_jwt`, "A newly signed JWT" with `cdr_arrangement_id`. Data holders "**MAY** additionally send a duplicate of the _cdr_arrangement_id_ as a form parameter". The data recipient "**MUST NOT** reject requests including the _cdr_arrangement_id_ as a form parameter", and "**MUST** validate it is identical" to the value in the JWT. "if the Self-Signed JWT claims are presented in the 'CDR Arrangement JWT', Data Recipient Software Products **MUST** validate in accordance with ... Self-Signed JWT Client Authentication". (S1)
- "If the _cdr_arrangement_id_ is not related to the client making the call it **MUST** be rejected." (S1)
- Responses: "204 No Content | Success" and "422 Unprocessable Entity | Invalid Arrangement ID | The client submitted an invalid arrangement identifier or the identifier could not be found. The server **MUST** respond with Invalid Consent Arrangement." These are "in addition to error responses covered by normative references", and errors use the error structure of the Payload Conventions. (S1)
- The error `urn:au-cds:error:cds-all:Authorisation/InvalidArrangement`: "The arrangement being executed has previously been revoked and no further action will be taken." "The error _detail_ is the CDR Arrangement ID". "This error code **MUST** be supported for the Data Recipient Software Product and Data Holder CDR Arrangement Revocation endpoint." (S1, `standards/_errors.md`)
- The response codes table: 400 for a "malformed, missing or non-compliant JSON body or URL parameters", 401 for an "Authorization header missing or invalid token", 405 for a method that is not supported, and 415 for a payload format that is not supported (S1, `standards/_response-codes.md`).
- RFC 6750: for `invalid_token`, the resource server "SHOULD respond with the HTTP 401 (Unauthorized) status code", with a `WWW-Authenticate` header (S7).
- Version: the Endpoint Version Schedule lists the endpoint with the standards version 1.5.0, not an endpoint version (S1, `_data-recipients.md`). The bank sends no `x-v` (section 1). Analysis: the endpoint has no `x-v`, as the other endpoints of the security profile.
- Self-signed JWT authentication of a data holder (S1, Client Authentication):
  - "Data Recipient Software Products **MUST** authenticate Data Holders and the CDR Register using the Self-signed JWT Client Authentication method."
  - Required claims: `iss` and `sub` ("The client ID of the bearer"), `aud`, `jti` and `exp`. `iat` is optional. "the _client_id_ is the 'Data Holder Brand ID' as issued by CDR Register."
  - `aud`: "The Data Holder or Data Recipient Software Product **MUST** verify that it is an intended audience". For an endpoint of a data recipient, "**From July 31st 2022:** The Resource Path for the endpoint being accessed **MUST** be used."
  - The JWT is sent with "the 'Authorization Request Header Field' mechanism" of RFC 6750 section 2.1.
  - "self-signed JWTs are one-time use only. The authenticating server **MUST** reject JWTs reuse."
- The key: the Register gives `authDetails` for each brand, with `registerUType` `SIGNED-JWT` and "`jwksEndpoint`: JWKS endpoint used for authentication by the Data Holder with the Data Recipient" (S2).
- FAPI 1.0 Advanced section 8.6: the algorithms are PS256 and ES256 (S6).

### Analysis: the endpoint

- The checks, in this sequence:
  1. A `POST` with a bearer JWT. Else 401 with `WWW-Authenticate: Bearer`.
  2. The `iss` is the brand ID of a data holder brand in the last copy of the Register, and `sub` equals `iss`. Else 401.
  3. The signature, PS256 or ES256, with a key of the `jwksEndpoint` of that brand. Else 401.
  4. `aud` is the URL of the endpoint from the recipient base URI of the software product. `exp` is in the future, with the clock leeway of [AUTH-0251](../../pkg/authserver/design/client-authentication.md#auth-0251). The `jti` was not used before. Else 401.
  5. The form has `cdr_arrangement_jwt`, with the same checks of the signature and the claims, and a `cdr_arrangement_id`. When the form also has `cdr_arrangement_id`, it is the same value. Else 400.
  6. The arrangement is a current consent of the data recipient whose bank brand ID is the `iss`. Else 422 `InvalidArrangement`, with the arrangement ID as the detail. Thus an arrangement of a different bank, an unknown arrangement and an arrangement that ended all give 422.
  7. The data recipient records the notice and gives 204.
- A second notice for the same arrangement gives 422, because the arrangement ended. The bank then completes the notice (DH-0933).
- Respond in less than 10 seconds, the timeout of the bank (DH-0934). Thus the request records the notice only. The job deletes the data later.
- The `jti` store needs to keep each `jti` for more than the lifetime of the JWT and the leeway. The bank uses 5 minutes (DH-0931), but the CDS gives no maximum. The rule of [AUTH-0250](../../pkg/authserver/design/client-authentication.md#auth-0250) is a pattern.
- `pkg/cdrclient` needs `authDetails` in `DataHolderBrand`. The verification of the JWT is code of the service, because no other component verifies a JWT of a data holder (the non-goal of `pkg/cdrclient`).
- A JWKS needs a cache with a fetch again for an unknown `kid`, as the Register and the bank do for the JWKS of a software product.
- The arrangement lookup needs the `cdr_arrangement_id` after the deletion of the tokens, for the 422. A column in the `consents` table, with an index, gives it.
- The status of the bank brand on the Register: the CDS gives no rule for a data recipient. In our interpretation, any brand in the copy of the Register can send a notice.
- Telemetry: the span has the route pattern, the status and the brand ID of the caller. It has no `cdr_arrangement_id` ([DR-0829](../../services/datarecipient/design/consent.md#dr-0829) pattern, ADR 0006).

### Facts: the notice and the expiry

- Rule 4.14(3): when a data holder notifies the withdrawal of an authorisation under rule 4.26A, "the collection consent expires when the accredited person receives that notification." Note: "This would not result in the use consent relating to any CDR data that had already been collected expiring. However, see the notification requirement of rule 4.18A." (S3)
- Rule 4.14(1)(d): a consent expires "at the end of the period the CDR consumer consented to" (S3). Rule 4.14(1)(c): 12 months at most for this brand.
- Rule 9.3(2)(c): the records include "notifications of withdrawals of authorisations received from data holders" (S3).

### Analysis: the use consent after a notice

| Option | After the notice | Rule basis | Cost |
|---|---|---|---|
| A. The use consent stays current until its period ends or the member withdraws it | No collection. The accounts and the transactions stay, with a message that the bank stopped the sharing. The member can withdraw the use consent, and then the data recipient deletes the data. A 4.18A notice goes to the member (milestone 3). The 90-day notifications continue for the use consent. | Rule 4.14(3) and its note, rule 4.18A | One more state of a connection: "collection ended, use current". |
| B. The data recipient also deletes the data at the notice | The connection goes to the ended list. | No rule ends the use consent. The use consent stays current with no data, and rules 4.18A and 4.20 still apply to it. | A current use consent with no data, which the member must still withdraw. |
| C. The consent page says that the use ends when the collection ends | Same as B, but the use consent also expires. | Rule 4.11(1)(b)(iv) gives "a specified period of time". A period that ends at an event is not clearly a specified period. | A change of the consent text (a new version, DR-0832). |

- Analysis: Option A is the reference behaviour of the rules. It also shows the lab users the effect of rule 4.14(3).

### Facts: the deletion of redundant data

- Section 56EO(2) of the Act: when the entity "no longer needs any of that CDR data" for a purpose that the rules permit, it "must take the steps specified in the consumer data rules to destroy the redundant data or to ensure that the redundant data is de-identified" (S4).
- Rule 7.13(2): "The step is to apply the CDR data deletion process to the redundant data." Rule 7.13 applies because rule 7.12 does not: the brand gives the statement of rule 4.17(1)(a), not (b) or (c). (S3)
- Rule 1.18: "(a) delete, to the extent reasonably practicable, that CDR data and any copies of that CDR data; (b) make a record to evidence the deletion; and (c) where another person holds the CDR data on its behalf ... direct that person to notify it" (S3).
- The Act and the Rules give no time limit for the deletion. They do not use the words "as soon as practicable" for it. The OAIC guidelines can give a time, but this research could not read them.
- The data recipient deletes within 1 hour after the end of a consent now ([DR-0835](../../services/datarecipient/design/consent.md#dr-0835)).

### Facts: the records that stay

- Rule 9.3(2) gives the records of an accredited data recipient. For this brand: "(a) all consents, including ... the uses", "(b) amendments to or withdrawals of consents", "(c) notifications of withdrawals of authorisations received from data holders", "(e) collections of CDR data", "(f) elections to delete and withdrawals of those elections", "(g) the use of CDR data", "(h) the processes by which the accredited data recipient asks CDR consumers for their consent ... including a video of each process" (S3).
- Rule 9.3(3): "Each record ... must include the date and time when the record was made and, if applicable, the date and time when the event described by the record occurred." Rule 9.3(5): "Each record ... must be kept for a period of 6 years beginning on the day the record was created." (S3)
- The events hold no CDR data ([DR-0829](../../services/datarecipient/design/consent.md#dr-0829)), so they stay after the deletion, and the application cannot delete them (section 1).

### Recommendations

- The endpoint on the public listener, with the checks above. 204, 400, 401 and 422 with the CDS error structure. No `x-v`. DR-0704 and DR-0751 change.
- A new event for the notice, for example `AuthorisationWithdrawnAtBank`, with the time of the receipt. The collection consent expires at that time. No call to the revocation endpoint of the bank (CDS exception). The job deletes the tokens, because the bank revoked them.
- Option A for the use consent. A decision of the repository owner, because it changes what a lab user sees after a withdrawal at the bank.
- Keep "needs attention" (DR-1020) for a bank that sends no notice, for example a data holder of a team, or a notice that failed. With a notice, the connection shows "the bank stopped the sharing".
- Expiry: no change. The consent job ends both consents at the end of the period, deletes the data within 1 hour, and does not call the bank.
- Deletion: keep 1 hour as the time of the lab. Prove it in-process with the clock of `ConsentEnds`.

## 4. Milestone 3: CDR receipts and notifications

### Facts

- Rule 4.18: the accredited person gives "a notice that complies with the data standards as soon as practicable after the CDR consumer: (a) gives the accredited person a collection consent, use consent or disclosure consent; or (b) amends ...; or (c) withdraws a collection consent, use consent or disclosure consent given to an accredited person in accordance with rule 4.13." It is a civil penalty provision. (S3)
- The CDS receipt content: "The name of the person the CDR consumer gave consent to", "The purpose of the consent(s)", for a collection consent "the name of each CDR participant", "A description of the data for which the consent was given", "The duration or expiry date(s) of the relevant consent", and "Instructions for how the consent can be reviewed and, for an active consent, withdrawn, including by using a simple alternative method of communication to be made available by the data recipient for the purposes of withdrawal." Delivery: "**MUST** be given in writing otherwise than through the consumer dashboard." (S1, CDR Receipts)
- The DSB CX Guidelines: "Where separate consents are granted in a single flow, data recipients may provide a single CDR receipt" (4CM3.00.10). The receipt should include the CDR policy (4CM3.00.09). (S5, CDR receipts)
- Rule 4.18A: when the collection consent expires but the use consent is current, the accredited person notifies the consumer "as soon as practicable after the collection consent expires that, at any time, they: (a) may withdraw the use consent or disclosure consent; and (b) may make the election to delete redundant data in respect of that CDR data under rule 4.16." It is "in writing otherwise than through the CDR consumer’s consumer dashboard", and it "may also be included" in the dashboard. It is a civil penalty provision. (S3)
- Rule 4.20(1): the rule applies when "(a) the consent is current; and (b) 90 days have elapsed since the latest of the following: (i) the CDR consumer gave the consent; (ia) the CDR consumer last amended the consent; (ii) the CDR consumer last used their consumer dashboard; (iii) the accredited person last notified the CDR consumer that the consent is still current." Rule 4.20(2): notify "in relation to each consent given by the CDR consumer that is still current, that the consent is still current". Rule 4.20(3): "in accordance with the data standards". (S3)
- The CDS 90-day content: MUST "The name of the person the CDR consumer gave consent to", "The purpose of the consent(s)" and "Instructions for how the consent(s) can be reviewed, which **MAY** include details, links, or interactive components that direct the consumer to their consumer dashboard". SHOULD "the name of each CDR participant, or number of participants" and "The expiry date(s) of the relevant consent". Delivery: "in writing otherwise than through the consumer dashboard". (S1, 90-day notifications)
- The DSB CX Guidelines: "Data recipients should provide a consolidated notification when multiple consents align with CDR Rule 4.20(1)" (4CM4.00.08, MAY) (S5, 90-day notifications).
- The repository: "The suite does not check a time rule with a longer period. A Go test that controls the time proves it in-process" ([CONF-0028](../../conformance/DESIGN.md#conf-0028)). A fixed wait in a conformance test is 2 seconds or less ([CONF-0025](../../conformance/DESIGN.md#conf-0025)).

### Analysis

- The receipt after a consent: the member gives the consent at "I agree" ([DR-0823](../../services/datarecipient/design/consent.md#dr-0823)), but the expiry date is known only after the authorisation ([DR-0834](../../services/datarecipient/design/consent.md#dr-0834)), and the bank can refuse. A receipt after `AuthorisationGranted` has each item of the content. A receipt at "I agree" for a flow that fails tells the member of a consent with no effect.
- One receipt for the two consents of one page (4CM3.00.10).
- No receipt goes for an expiry or a notice from the bank, because rule 4.18 lists only a give, an amendment and a withdrawal "in accordance with rule 4.13". A notice from the bank gives the 4.18A notice instead (with Option A of section 3).
- The 4.18A notice of this brand: item (b) has nothing to say, because rule 4.16 does not apply ([DR-0853](../../services/datarecipient/design/consent.md#dr-0853)). The notice says that the member can withdraw the use consent at any time, and that the brand then deletes the data.
- The 90-day clock: "last used their consumer dashboard" is for each member, not for each consent. The data recipient needs the time of the last use of the dashboard of each member, in a table (it is not a fact of a consent). In our interpretation, a view of the dashboard page by the member is a use.
- The due time of a consent is 90 days after the latest of: the consent, the last use of the dashboard by the member, and the last 90-day notification for the consent. One email lists each current consent that is due.
- With Option A of section 3, a use consent after a notice from the bank is current, so it gets 90-day notifications.
- An in-process proof: a use case with a `Now` function and a store test with `databasetest.New(t)`. The test gives a consent and a clock at 89 days (no email), 90 days (one email), and 90 days after a use of the dashboard (no email). It uses the times in the event payload, because `recorded_at` is the time of the database (section 1). A fake mailer checks the content.
- A browser test against the lab can read the receipt in the mail sink after a connection and after a withdrawal, with no wait, because the receipt goes at once.

### Recommendations

- One receipt email after `AuthorisationGranted`, and one after each withdrawal (also a replacement). The content of the CDS, the CDR policy link, and the alternative method of section 2.
- A 4.18A email after a notice from the bank, with Option A of section 3.
- A periodic job for the 90-day notifications, for example each hour, with one email for each member that lists each due consent. A table with the last use of the dashboard by each member, and a record of each notification (a new consent event, for rule 9.3 and the due time).
- An email that the data recipient cannot send stays pending, and the job tries again at its next run. The span records the failure ([DR-0514](../../services/datarecipient/design/email.md#dr-0514) pattern).
- Prove the 90 days and the expiry in-process with a controlled clock. Prove the receipt in the mail sink with a browser test.
- DR-0838 and DR-0857 change.

## 5. Milestone 4: the copy of the records

### Facts

- Rule 9.5(2): a CDR consumer "may request an accredited data recipient for copies of records relating to the information referred to in: (a) paragraphs 9.3(2)(a), (b), (c), (d), (da), (e), (ea), (eb), (ec), (ed), (ee), (ef), (eg), (f) and (m)" (S3).
- Rule 9.5(3): "A request under this rule must be in the form (if any) approved by the Commission for the purposes of this subrule." Rule 9.5(4): the person "must provide the requested copies, in the form (if any) approved by the Commission for the purposes of this rule, as soon as practicable, but no later than 10 business days, after receiving the request." It is a civil penalty provision. Rule 9.5(6): no fee. (S3)
- The ACCC approved forms "for the purposes of rule 9.4" (the reports) (S8). This research found no form that the ACCC approved under rule 9.5(3) or (4). The DSB CX Guidelines list rule 9.5(2) as a MUST item and name no form (S5, 4CM1.00.36). The ACCC and CDR support pages for forms did not answer, so the result is not certain.
- The DSB CX Guidelines: data recipients may "Allow download or request of a sharing arrangement record and receipts" (4CM1.00.27, MAY) (S5).

### Analysis: the records of rule 9.5(2) for this brand

| Paragraph of rule 9.3(2) | Record | Source in the data recipient |
|---|---|---|
| (a) consents and their uses | Each consent: the bank, the scopes, the sharing period, the version of the consent text and its use, the time, the authorisation or the refusal, the `cdr_arrangement_id` and the expiry | `ConsentGiven`, `AuthorisationGranted`, `AuthorisationNotGranted`, the text of each version (DR-0832) |
| (b) amendments and withdrawals | Each withdrawal and its method, each replacement | New `ConsentWithdrawn`, `ConsentReplaced` |
| (c) notices from data holders | Each notice and the time of its receipt | New event of milestone 2 |
| (d), (da) complaint data and complaints | None. The brand has no complaint function (project scope). | The copy says "none". |
| (e) collections | Each run: the start, the end, the trigger, the counts, or the reason of a failure | `CollectionSucceeded`, `CollectionFailed` |
| (ea) to (eg) disclosures, insights, business consumers | None. The brand has none of these functions. | Not in the copy. |
| (f) elections to delete | None ([DR-0853](../../services/datarecipient/design/consent.md#dr-0853)) | The copy says that the brand deletes all redundant data. |
| (m) terms and conditions | None. The brand has no terms of service ([DR-0652](../../services/datarecipient/design/deployment.md#dr-0652)). | The copy says "none", or links the CDR policy. |

- Each row has the time of the record (`recorded_at`) and, when different, the time of the event (rule 9.3(3)). The expiry, the deletion (rule 1.18(b)) and the 90-day notifications are not in the list of rule 9.5(2), but the project acceptance criteria ask for the full history. A copy with them gives more than the rule, and this is permitted.
- A download with no wait meets "as soon as practicable" and the 10 business days.
- The copy contains the member ID and the consent IDs. Its response needs `Cache-Control: no-store`, as each response with collected data ([DR-1117](../../services/datarecipient/design/accounts-and-transactions.md#dr-1117)).

### Recommendations

- No approved form: the copy is a JSON download and a printable page in the web app, as the repository owner decided. Record a judgement that cites rule 9.5(3) and (4), and the search of this note.
- One copy for each member, with each consent and its history, from the events. The JSON has a format version, so that a later change can add fields.
- The dashboard statement of rule 1.14(3A) links to the copy.

## 6. Conformance tests of the revocation endpoint

### Facts

- "A test package that acts as a participant has its own participants in the seed files and its own listen ports. A test package that acts as no participant has no participants and no listen ports" ([CONF-0020](../../conformance/DESIGN.md#conf-0020)). The package `conformance/datarecipient` "acts as no software product" (`conformance/datarecipient/datarecipient_test.go:3`).
- The suite tests only CDR behaviour through the network interfaces. A test can use a different interface to set up a state (ADR 0019). The data holder tests already read the end reason and the outcome of a notice from the operator interface of the bank ([CONF-0029](../../conformance/DESIGN.md#conf-0029)). The connection test signs up a member and connects through the web app API ([CONF-0065](../../conformance/DESIGN.md#conf-0065)).
- The bank operator can withdraw an arrangement ([DH-0913](../../services/dataholder/design/end-of-an-arrangement.md#dh-0913)), and the bank then sends the notice ([DH-0916](../../services/dataholder/design/end-of-an-arrangement.md#dh-0916)).
- The suite already serves a JWKS and the endpoints of the software products that it acts as ([CONF-0011](../../conformance/DESIGN.md#conf-0011), `conformance/internal/labtest/recipient.go:110`).
- The data recipient offers only an ACTIVE brand with the industry `banking` ([DR-0719](../../services/datarecipient/design/participation.md#dr-0719)), but it gets the brands of all industries from the Register (section 1). The seed already has brands with other industries, for example `Mock Energy` (`services/register/seed/example.json`).
- The data recipient copies the Register at start-up and each `REGISTER_CACHE_INTERVAL` ([DR-0716](../../services/datarecipient/design/participation.md#dr-0716)). A brand that a test adds through the operator interface is not in its copy until the next interval.

### Options

| Option | What the suite does | Cases that it covers | Cost |
|---|---|---|---|
| A. A real bank, and no participant | Connect a member to `wattle-bank` (as CONF-0065), withdraw the arrangement with the operator interface of the bank, and read the outcome of the notice from the bank (CONF-0029) and the ended consent from the web app API. Send invalid requests with no participant. | 204 and its effect. 401 with no `Authorization`, with a JWT signed by a key of the suite with `iss` of `wattle-bank`, and with an `iss` that is not a brand. | No seed change. Two new exceptions, as CONF-0029 and CONF-0065. No test can make a JWT that the data recipient accepts, so it cannot test 422, an arrangement of a different bank, a replay of a `jti`, a wrong `aud`, an expired `exp` or two different arrangement IDs. |
| B. A test data holder brand in the seed, with a JWKS that the suite serves | A new package that acts as a data holder brand. Its seed record has a `jwksEndpoint` on a listen port of the suite, and an industry that is not `banking`, so that no web app offers it. The suite signs each JWT. | 422 for an unknown arrangement and for an arrangement of `wattle-bank` (not related), 401 for a replay, a wrong `aud`, an expired `exp` and a wrong key, 400 for two different arrangement IDs. | A seed record and a port in Compose and in the cluster Job. No 204, because the test brand has no arrangement with the data recipient. |

### Analysis

- Only a real bank gives an arrangement that the data recipient knows, so only Option A gives a 204. Only a key that the Register publishes gives a JWT that passes the signature check, so only Option B gives the checks after the signature.
- The checks after the signature are the security checks of the endpoint: a notice from a bank must not end the consent of a different bank.
- The test brand must be in the seed, not added by a test, because of the cache of the Register copy.
- Option B follows CONF-0020: the new package has its own participant and port. It also follows [CONF-0022](../../conformance/DESIGN.md#conf-0022), because no other test uses its brand.

### Recommendation

- A and B together in milestone 2. A in `conformance/datarecipient`: one sequence test of a withdrawal at the bank and its notice, and the 401 cases with no participant. B in a new package that acts as a test data holder brand, for the cases after the signature. Each in-process rule (the 1 hour of the deletion, the `jti` lifetime) stays a Go test.

## 7. Risks and decisions for the requirements PRs

| Milestone | Item | Options | Recommendation |
|---|---|---|---|
| 1 | The withdrawal action | A. One action for both consents. B. Stop the collection, and delete the data, as two actions. | A. |
| 1 | The words of the message of rule 1.14(1)(d) | A CDS standard. Our own words. | Our own words, with a judgement: CDS 1.36.0 has no standard for this brand. |
| 1 | The call to the bank at a withdrawal | In the request, with the job after a failure. Only the job. | In the request, with the job after a failure (1 hour, as DR-0922). |
| 1 | A consent with no authorisation on the dashboard | Show it in the ended list. Hide it. | Show it, because rule 1.14(3) says "for each consent". |
| 1 | The replacement | A new kind of end. A withdrawal on the dashboard. | A withdrawal: a message before the action and a receipt. |
| 1 | The simple alternative method of rule 4.13(1)(b) | An email address with a production gap. An operator command. | An email address of the brand in the CDR policy and each receipt, and a production gap entry. A decision of the repository owner. |
| 1 | The statement of rule 1.14(3A) before milestone 4 | Email. Wait for the copy. | A statement with the email address in milestone 1, then a link to the copy in milestone 4. |
| 2 | The use consent after a notice from the bank | A. It stays current, with the data and a 4.18A notice. B. Delete at the notice. C. A change of the consent text. | A. A decision of the repository owner. |
| 2 | "Needs attention" | Remove it. Keep it as a fallback. | Keep it for a bank that sends no notice. |
| 2 | The verification of a JWT of a data holder | In `pkg/cdrclient`. In the service. | In the service, with `authDetails` in `cdrclient.DataHolderBrand`. |
| 2 | The status of the response for two different arrangement IDs | 400. 422. | 400, because the request is not valid. 422 is for an arrangement that is not valid. |
| 2 | The status of a bank brand that sends a notice | Only ACTIVE. Each brand in the copy of the Register. | Each brand in the copy. The CDS gives no rule. |
| 2 | Conformance | A. A real bank. B. A test data holder brand. | A and B together (section 6). |
| 3 | The time of the receipt for a new consent | At "I agree". After the authorisation. | After the authorisation, with a judgement. No receipt for a flow with no authorisation. |
| 3 | A use of the dashboard for rule 4.20 | Each view of the dashboard page. Each sign-in. | Each view of the dashboard page, in a table for each member. |
| 3 | The 90-day email | One for each consent. One for each member. | One for each member, with each due consent (DSB 4CM4.00.08). |
| 4 | The approved form (project open question) | No form found. A form exists. | No form was found. Use the JSON download and the printable page, as the owner decided, with a judgement. Check again before the requirements PR. |
| 4 | Records of no function (complaints, disclosures, elections, terms) | Leave out. State "none". | State "none" for (d), (da), (f) and (m). Leave out (ea) to (eg). |

## Main findings

- The notice to the data holder after a withdrawal is rule 4.18AA(2)(a), with the CDS CDR Arrangement Revocation call. Rule 4.18B applies only to an AP disclosure consent.
- CDS 1.36.0 has no dashboard standard for a data recipient, and its withdrawal standards do not apply to a brand that deletes all redundant data. The brand writes the message of rule 1.14(1)(d) in its own words.
- Rule 1.14(3) applies to each consent, also an ended consent. Rule 1.14(3A) requires a statement about the copy of rule 9.5 on the dashboard from milestone 1.
- A notice from the bank ends only the collection consent (rule 4.14(3)). The use consent stays current, so rule 4.18A requires a notice, and rule 4.20 still applies.
- The replacement of a connection has no basis in rule 4.14 unless it is a withdrawal on the dashboard, which then needs a receipt.
- Rule 4.13(1)(b) requires a simple alternative method of withdrawal, and the CDS receipt content requires instructions for it. The data recipient has no operator interface.
- The data recipient endpoint has no `x-v`. It must accept the `cdr_arrangement_jwt`, verify both JWTs with the `jwksEndpoint` of the brand on the Register, check `aud` against the resource path, refuse a reused `jti`, and give 422 for an arrangement of a different bank.
- `pkg/cdrclient` does not read `authDetails`, so the data recipient does not know the JWKS of a bank now.
- The Act and the Rules give no time limit for the deletion of redundant data.
- The receipt covers a give and a withdrawal by the consumer only. An expiry or a notice from the bank gives no receipt.
- The 90-day clock of a consent also resets when the member uses the dashboard, so the data recipient needs the time of the last use for each member.
- No ACCC form for rule 9.5 was found. The ACCC approved forms for rule 9.4 only.
- A real bank gives the only 204 test of the endpoint. A test data holder brand in the seed gives the only tests of the checks after the signature.
