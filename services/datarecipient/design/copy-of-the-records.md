# Mock data recipient: Copy of the records

This area covers the copy of the records that a member can get from the consumer dashboard: the request, delivery as a JSON file and as a printable page, and the content. For each of the member's consents, the copy contains every rule 9.3(2) record that applies to the brand.

## Request and delivery

- <a id="dr-1303"></a>**DR-1303** After the groups of consents, the consumer dashboard has a section "Your records" with [the rule 1.14(3A) statement](consumer-dashboard.md#dr-1177) and the actions "Download records" and "Print records". ([CDR Rules][cdr-rules], rule 1.14(3A) and rule 9.5(2); [Judgement: a JSON file and a printable page at once, with no approved form](#dr-1333))
- <a id="dr-1304"></a>**DR-1304** "Download records" returns the copy as a JSON file, and "Print records" opens the records' printable page. ([Judgement: a JSON file and a printable page at once, with no approved form](#dr-1333))
- <a id="dr-1305"></a>**DR-1305** The data recipient returns the copy in the response to the request, with no wait and no approval, so a copy made after a withdrawal includes the withdrawal. ([CDR Rules][cdr-rules], rule 9.5(4); [Judgement: a JSON file and a printable page at once, with no approved form](#dr-1333))
- <a id="dr-1306"></a>**DR-1306** The copy is free, and the data recipient sets no limit on how many copies a member can request. ([CDR Rules][cdr-rules], rule 9.5(6))
- <a id="dr-1307"></a>**DR-1307** The copy and the printable page need a session and the member details. The API returns only the session member's copy, and its request carries no member ID. ([every page with member data needs a session](sign-in.md#dr-0412); [the member details before every other page](sign-up.md#dr-0321); [OWASP ASVS 5.0, 8.2.2][asvs-v8])
- <a id="dr-1308"></a>**DR-1308** The JSON file has the media type `application/json` and a `Content-Disposition` of `attachment`. Its file name contains the brand and the copy date, for example `sorrel-records-2026-11-29.json`. ([RFC 6266, section 4][rfc6266-disposition]; [RFC 8259][rfc8259])
- <a id="dr-1309"></a>**DR-1309** The web app's OpenAPI document defines the JSON file's schema. ([Judgement: API contracts in OpenAPI (ADR 0017)][adr-0017])
- <a id="dr-1310"></a>**DR-1310** Each response that carries the copy has `Cache-Control: no-store`. ([OWASP ASVS 5.0, 14.3.2][asvs-v14]; [no storing of responses that contain collected data](accounts-and-transactions.md#dr-1117))
- <a id="dr-1311"></a>**DR-1311** The printable page shows the same records as the JSON file, in the same order. It has the action "Print", which opens the browser's print dialog. ([Judgement: a JSON file and a printable page at once, with no approved form](#dr-1333))
- <a id="dr-1312"></a>**DR-1312** On paper, the printable page has no web app header, footer or action, and each record prints in full. ([Judgement: a JSON file and a printable page at once, with no approved form](#dr-1333))

## Content of the copy

- <a id="dr-1313"></a>**DR-1313** The copy contains the format version `1`, the brand name, the accreditation number and the time at which the data recipient made the copy. It contains no member details. ([CDR Rules][cdr-rules], rule 9.5(2); [Judgement: a copy from the consent events only, with no collected data](#dr-1334))
- <a id="dr-1314"></a>**DR-1314** The copy contains every consent of the member, current and ended, newest first, including a consent without authorisation. ([CDR Rules][cdr-rules], rule 9.3(2)(a) and rule 9.5(2); [Judgement: each consent on the dashboard, with no time limit](consumer-dashboard.md#dr-1187))
- <a id="dr-1315"></a>**DR-1315** For each consent, the copy contains these items. ([CDR Rules][cdr-rules], rule 9.3(2)(a); [Judgement: a copy from the consent events only, with no collected data](#dr-1334))
  - the consent ID
  - the bank's brand ID, and its brand name when the list of banks includes the bank
  - each scope, and each data cluster with its permissions in [the consent page's language](consent.md#dr-0806)
  - how the data is used, in [the consent page's words](consent.md#dr-0810)
  - the sharing period and the consent text version
  - the `cdr_arrangement_id`, when the bank granted the authorisation
  - the [state of the consent](consumer-dashboard.md#dr-1162) at the time of the copy, with its status badge text
- <a id="dr-1316"></a>**DR-1316** For each consent, the copy lists every record in the consent's stream, oldest first. ([CDR Rules][cdr-rules], rule 9.3(2) and rule 9.5(2); [Judgement: each event of the stream in the copy](#dr-1335))
- <a id="dr-1317"></a>**DR-1317** Each record in the copy has its kind, the time at which the data recipient recorded it, and the time of its event. When the event has no time of its own, the event time is the record time. ([CDR Rules][cdr-rules], rule 9.3(3); [event times](consent.md#dr-0830))
- <a id="dr-1318"></a>**DR-1318** The JSON file gives every time in UTC in RFC 3339 format. The printable page shows every time as [a date with a time](../../../web/packages/ui/design/content.md#ui-0155). ([RFC 3339, section 5.6][rfc3339-format])

## Records of a consent

Each row describes one kind of record in a consent's stream: its kind in the JSON file, the items that the copy contains, and the time of its event.

| ID | Record | Kind | Items | Time of the event | Source |
|---|---|---|---|---|---|
| <a id="dr-1319"></a>**DR-1319** | The member gave the consent | `consent_given` | The ID of the consent that it replaces, when it is [a replacement](authorisation.md#dr-0920) | The time at which the member agreed | [CDR Rules][cdr-rules], rule 9.3(2)(a) |
| <a id="dr-1320"></a>**DR-1320** | The bank granted the authorisation | `authorisation_granted` | The `cdr_arrangement_id` and the time at which the consent expires | The time of the record | [CDR Rules][cdr-rules], rule 9.3(2)(a) |
| <a id="dr-1321"></a>**DR-1321** | The authorisation flow ended without authorisation | `authorisation_not_granted` | [The error code](consent.md#dr-0840) | The time at which the flow ended | [CDR Rules][cdr-rules], rule 9.3(2)(a) |
| <a id="dr-1322"></a>**DR-1322** | A collection run succeeded | `collection_succeeded` | The start time, the trigger, and the number of accounts and transactions | The end time of the run | [CDR Rules][cdr-rules], rule 9.3(2)(e); [the record of a successful run](data-collection.md#dr-1015) |
| <a id="dr-1323"></a>**DR-1323** | A collection run failed | `collection_failed` | The start time, the trigger and the reason | The end time of the run | [CDR Rules][cdr-rules], rule 9.3(2)(e); [the record of a failed run](data-collection.md#dr-1016) |
| <a id="dr-1324"></a>**DR-1324** | The bank notified the end of the arrangement | `notice_from_bank` | The data holder brand ID, and its brand name when the list of banks includes the bank | The time the notice arrived | [CDR Rules][cdr-rules], rule 9.3(2)(c); [the record of a notice](consent.md#dr-1243) |
| <a id="dr-1325"></a>**DR-1325** | The member withdrew the consent | `consent_withdrawn` | The method: the dashboard, or a replacement with the ID of the new consent. The consents that it ended: the collection consent and the use consent, or the use consent only. | The time of the request | [CDR Rules][cdr-rules], rule 9.3(2)(b); [the record of a withdrawal](consent.md#dr-1196) |
| <a id="dr-1326"></a>**DR-1326** | The consent expired | `consent_expired` | None | The expiry time | [CDR Rules][cdr-rules], rule 9.3(2)(a); [the expiry time](consent.md#dr-1250); [Judgement: each event of the stream in the copy](#dr-1335) |
| <a id="dr-1327"></a>**DR-1327** | The data recipient deleted the collected data | `data_deleted` | None | The time of the record | [CDR Rules][cdr-rules], rule 1.18(b); [Judgement: each event of the stream in the copy](#dr-1335) |
| <a id="dr-1328"></a>**DR-1328** | The data recipient sent a CDR receipt or a notification | `notification_sent` | [The kind of notification](notifications.md#dr-1288) | The time it was sent | [Judgement: a record of each notification in the stream of the consent](notifications.md#dr-1298); [Judgement: each event of the stream in the copy](#dr-1335) |

## Records with no content

Each row names a paragraph of rule 9.3(2), listed in rule 9.5(2), for which the brand keeps no record. The copy names the paragraph and says "None", with the reason.

| ID | Paragraph of rule 9.3(2) | Reason in the copy | Source |
|---|---|---|---|
| <a id="dr-1329"></a>**DR-1329** | (d) CDR complaint data, and (da) CDR consumer complaints | The brand keeps no complaint records in the lab. | [CDR Rules][cdr-rules], rule 9.3(2)(d) and (da); [no record of complaints](README.md#non-goals); [Judgement: "None" for each record of a function that the brand does not have](#dr-1336) |
| <a id="dr-1330"></a>**DR-1330** | (f) elections to delete, and withdrawals of those elections | The brand deletes all redundant data, so the member makes no election. | [CDR Rules][cdr-rules], rule 9.3(2)(f); [Judgement: no election to delete, because the brand deletes all redundant data](consent.md#dr-0853); [Judgement: "None" for each record of a function that the brand does not have](#dr-1336) |
| <a id="dr-1331"></a>**DR-1331** | (m) terms and conditions | The brand has no terms and conditions, so the copy links the CDR policy. | [CDR Rules][cdr-rules], rule 9.3(2)(m); [Judgement: the CDR policy as the policy and the terms of the software product](deployment.md#dr-0652); [Judgement: "None" for each record of a function that the brand does not have](#dr-1336) |

## Source of the copy

- <a id="dr-1332"></a>**DR-1332** The data recipient makes the copy only from the member's consent streams, the list of banks and the text of each consent version. It does not read the collected data or [the records of the authorisation flows](consent.md#dr-0833). ([CDR Rules][cdr-rules], rule 9.3(5); [Judgement: a copy from the consent events only, with no collected data](#dr-1334))
- <a id="dr-1337"></a>**DR-1337** The copy contains no collected data and no token, for example no account ID, account name, balance, amount or transaction description. ([CDR Rules][cdr-rules], Schedule 2, Part 2; [Judgement: a copy from the consent events only, with no collected data](#dr-1334))
- <a id="dr-1338"></a>**DR-1338** Deleting a consent's collected data changes its copy only by adding the deletion record. For example, every collection run stays in the copy after a withdrawal. ([CDR Rules][cdr-rules], rule 9.3(5) and rule 1.18; [Judgement: a copy from the consent events only, with no collected data](#dr-1334))

## Telemetry

- <a id="dr-1339"></a>**DR-1339** Telemetry: a copy's span has only its format and outcome, for example `json` and `ok`. No span, metric or log contains a value from the copy. ([no personal information in telemetry](non-functional-requirements.md#dr-0002); [no CDR data in telemetry](non-functional-requirements.md#dr-0018); [no CDR data in telemetry (ADR 0006)][adr-0006])

## Judgements

### <a id="dr-1333"></a>DR-1333 A JSON file and a printable page at once, with no approved form

- Kind: choice
- Basis: Step 2. A request and the copies are "in the form (if any) approved by the Commission", within 10 business days ([CDR Rules][cdr-rules], rule 9.5(3) and (4)). The ACCC has not prescribed a form for rule 9.5(3) or (4). The consumer can ask in any form, and the copy must be one that the consumer can understand, "not only in a machine-readable format" ([CDR Support: Rule 9.5 – Requests from CDR consumers for copies of records][support-copies-of-records]). The forms page lists forms for rule 9.4 reports and for accreditation only ([CDR: Forms and templates][cdr-forms], observed on 2026-11-29: no form for rule 9.5). The DSB CX Guidelines permit downloading a sharing arrangement record and its receipts (4CM1.00.27) ([DSB CX Guidelines: Consent management (data recipient)][cx-consent-dr]).
- Reason: A copy in the response is "as soon as practicable", and the session identifies the member, so it needs no approval. A JSON file lets an engineer check the records with a tool, and the printable page lets a person read and keep them. An email to the contact address remains a request in another form.

### <a id="dr-1334"></a>DR-1334 A copy from the consent events only, with no collected data

- Kind: choice
- Basis: Step 3.1. The copies are copies of the rule 9.3(2) records ([CDR Rules][cdr-rules], rule 9.5(2)). A record of a collection records and explains the collection, not the collected data ([CDR Rules][cdr-rules], rule 9.3(2)(e)). The events contain no CDR data and remain after the deletion ([the content of an event](consent.md#dr-0829); [Judgement: one stream for each consent, with one event for each collection run](consent.md#dr-0856)).
- Reason: One source returns the same records before and after the deletion, which shows that the records stay for 6 years. The member sees the collected data in the web app while the consent is current, so a copy of it adds risk and no record. The `cdr_arrangement_id` identifies the arrangement at the bank, so the member can quote it to the bank.

### <a id="dr-1335"></a>DR-1335 Each event of the stream in the copy

- Kind: choice
- Basis: Step 3.1. Rule 9.5(2) lists the records of consents, withdrawals, notices and collections ([CDR Rules][cdr-rules], rule 9.5(2)). It does not list a deletion or notification record ([CDR Rules][cdr-rules], rule 1.18(b); [Judgement: a record of each notification in the stream of the consent](notifications.md#dr-1298)).
- Reason: The full history of each consent tells the member what the brand did with the consent, even after it ended. A copy with more records than the rule lists is permitted, and one list of the stream is less complex than a filter.

### <a id="dr-1336"></a>DR-1336 "None" for each record of a function that the brand does not have

- Kind: choice
- Basis: Step 3.1. Rule 9.5(2)(a) lists paragraphs (d), (da), (f) and (m) of rule 9.3(2) ([CDR Rules][cdr-rules], rule 9.5(2)(a)). The brand has no complaint records, election to delete or terms and conditions ([non-goals](README.md#non-goals)). Paragraphs (ea) to (eg) apply to disclosures and business consumers, and the brand offers no disclosure consent ([non-goals](README.md#non-goals)).
- Reason: A "None" with its reason tells the member that the brand did not leave out a record. Disclosures are not part of the brand's consents at all, so seven "None" items for them would add no information.

[adr-0006]: ../../../docs/adr/0006-telemetry.md
[adr-0017]: ../../../docs/adr/0017-console-api-contracts-in-openapi.md
[asvs-v8]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x17-V8-Authorization.md
[asvs-v14]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x23-V14-Data-Protection.md
[cdr-forms]: https://www.cdr.gov.au/resources/forms-and-templates
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cx-consent-dr]: https://cx.dsb.gov.au/consent-management/consent-management-data-recipient
[rfc3339-format]: https://www.rfc-editor.org/rfc/rfc3339#section-5.6
[rfc6266-disposition]: https://www.rfc-editor.org/rfc/rfc6266#section-4
[rfc8259]: https://www.rfc-editor.org/rfc/rfc8259
[support-copies-of-records]: https://cdr-support.zendesk.com/hc/en-us/articles/900004438886
