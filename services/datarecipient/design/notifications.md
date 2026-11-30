# Mock data recipient: Notifications

This area gives the emails that the data recipient sends to a member about their consents: the CDR receipt after a consent and after a withdrawal, the collection expiry notification, and the 90-day notification. Each email also obeys the rules of [the email area](email.md#dr-0504), for example the brand header, the light body and the statements at the end.

## CDR receipts

- <a id="dr-1261"></a>**DR-1261** After the bank gives the authorisation of a consent, the data recipient sends the member a CDR receipt of the consent. ([CDR Rules][cdr-rules], rule 4.18(a); [CDS: CDR Receipts][cds-cdr-receipts]; [Judgement: a CDR receipt only for a consent with an authorisation](#dr-1291))
- <a id="dr-1262"></a>**DR-1262** A consent with no authorisation gets no CDR receipt, also when the member withdraws it. For example, a flow that the member cancels at the bank gets no receipt. ([Judgement: a CDR receipt only for a consent with an authorisation](#dr-1291))
- <a id="dr-1263"></a>**DR-1263** After each [withdrawal](consent.md#dr-1196) of a consent with an authorisation, the data recipient sends the member a CDR receipt of the withdrawal. This includes "Stop sharing", "Delete data" and [a replacement](authorisation.md#dr-0920). ([CDR Rules][cdr-rules], rule 4.18(c) and rule 4.13(1)(a); [CDS: CDR Receipts][cds-cdr-receipts]; [Judgement: a replacement is a withdrawal on the dashboard](authorisation.md#dr-1205))
- <a id="dr-1264"></a>**DR-1264** The expiry of a consent and [a notice from the bank](consent.md#dr-1243) give no CDR receipt. ([CDR Rules][cdr-rules], rule 4.18)
- <a id="dr-1265"></a>**DR-1265** One CDR receipt covers the collection consent and the use consent of one consent. For example, a new connection gives one receipt, not two. ([DSB CX Guidelines: Consent management (data recipient)][cx-consent-dr]; [Judgement: one CDR receipt for the collection consent and the use consent](#dr-1292))

## Content of a CDR receipt

Each row gives one item of a CDR receipt, for the receipt of a consent and for the receipt of a withdrawal.

| ID | Item | Receipt of a consent | Receipt of a withdrawal | Source |
|---|---|---|---|---|
| <a id="dr-1266"></a>**DR-1266** | The data recipient | The brand name and the accreditation number, as on [the consent page](consent.md#dr-0804) | The same | [CDS: CDR Receipts][cds-cdr-receipts]; [CDR Rules][cdr-rules], rule 4.11(3)(a) and (b) |
| <a id="dr-1267"></a>**DR-1267** | The purpose | The use of the data, in the words of [the consent page](consent.md#dr-0810) | The same | [CDS: CDR Receipts][cds-cdr-receipts] |
| <a id="dr-1268"></a>**DR-1268** | The data holder | The brand name of the bank | The same | [CDS: CDR Receipts][cds-cdr-receipts] |
| <a id="dr-1269"></a>**DR-1269** | The data | Each data cluster of the scopes with its permissions, in [the language of the consent page](consent.md#dr-0806) | The same | [CDS: CDR Receipts][cds-cdr-receipts]; [CDS: Data Language Standards][cds-data-language] |
| <a id="dr-1270"></a>**DR-1270** | The dates | The date and the time at which the member agreed, the sharing period, and the date on which the consent expires | The date and the time of the withdrawal, and the consents that it ended: the collection consent and the use consent, or the use consent only | [CDS: CDR Receipts][cds-cdr-receipts]; [CDR Rules][cdr-rules], rule 4.14(1)(b) and (d) |
| <a id="dr-1271"></a>**DR-1271** | The review | A link to the consumer dashboard | The same | [CDS: CDR Receipts][cds-cdr-receipts]; [the base URI of each link](email.md#dr-0508) |
| <a id="dr-1272"></a>**DR-1272** | The withdrawal | The member can withdraw at any time with "Stop sharing" on the dashboard, or with an email to [the contact address](web-app.md#dr-1206). The brand gives effect to an email within 2 business days. The receipt shows the address. | None, because no consent of the withdrawal is current | [CDS: CDR Receipts][cds-cdr-receipts]; [CDR Rules][cdr-rules], rule 4.13(1) and (2); [Judgement: one contact address for the alternative method of withdrawal and the requests for records](consumer-dashboard.md#dr-1190) |
| <a id="dr-1273"></a>**DR-1273** | The CDR policy | A link to the CDR policy | The same | [DSB CX Guidelines: Consent management (data recipient)][cx-consent-dr] |

## Collection expiry notification

- <a id="dr-1274"></a>**DR-1274** When a collection consent expires and its use consent is current, the data recipient sends the member a collection expiry notification within 5 minutes. For example, the notification goes after [a notice from the bank](consent.md#dr-1243). ([CDR Rules][cdr-rules], rule 4.18A(1), (2) and (3); [Judgement: the receipts in the request, and the other emails from the job](#dr-1299))
- <a id="dr-1343"></a>**DR-1343** When the use consent is not current at the time of the send, the data recipient does not send the collection expiry notification. For example, a member who selects "Delete data" before the job runs, or a use consent whose expiry time passed, gets no notification. ([CDR Rules][cdr-rules], rule 4.18A(1)(b); [a consent is not current from its expiry time](consent.md#dr-1249))
- <a id="dr-1275"></a>**DR-1275** The collection expiry notification names the brand and the bank, and gives the date and the time at which the bank stopped the sharing. ([CDR Rules][cdr-rules], rule 4.18A(2); [the end of the collection by the bank](consent.md#dr-1243))
- <a id="dr-1276"></a>**DR-1276** The collection expiry notification gives these items. ([CDR Rules][cdr-rules], rule 4.18A(2)(a) and (b); [Judgement: a collection expiry notification with no election to delete](#dr-1293))
  - The brand keeps the data that it collected for the use until the date on which the use consent expires.
  - The member can withdraw the use consent at any time, with "Delete data" on the dashboard, or with an email to the contact address. The notification shows the address.
  - After the withdrawal, the brand deletes the data within 1 hour.
  - The brand deletes all redundant data, so the member does not need to ask for the deletion.
- <a id="dr-1277"></a>**DR-1277** The collection expiry notification has a link to the consumer dashboard. ([CDR Rules][cdr-rules], rule 4.18A(4); [the state "Ended by the bank" on the dashboard](consumer-dashboard.md#dr-1254))

## 90-day notifications

- <a id="dr-1278"></a>**DR-1278** Each time the data recipient gives the consents of the dashboard page to a member, it records that time as the last use of the dashboard by the member. It keeps one time for each member, in a table, not in an event. ([CDR Rules][cdr-rules], rule 4.20(1)(b)(ii); [Judgement: a view of the dashboard page is a use of the dashboard](#dr-1294))
- <a id="dr-1279"></a>**DR-1279** A current consent is due for a 90-day notification 90 days after the latest of these times. 90 days is 90 × 24 hours. ([CDR Rules][cdr-rules], rule 4.20(1); [Judgement: a 90-day clock from the times of the consent, the dashboard and the notification](#dr-1295))
  - the time at which the member agreed to the consent
  - the last use of the dashboard by the member
  - the time at which the data recipient sent the last 90-day notification that lists the consent
- <a id="dr-1280"></a>**DR-1280** A CDR receipt, a collection expiry notification, a sign-in and a view of a different page do not change the due time of a consent. For example, a member who only uses the home page gets a 90-day notification. ([CDR Rules][cdr-rules], rule 4.20(1)(b); [Judgement: a 90-day clock from the times of the consent, the dashboard and the notification](#dr-1295))
- <a id="dr-1281"></a>**DR-1281** Within 5 minutes after a consent of a member is due, the data recipient sends the member one 90-day notification. It lists each current consent of the member that is due at that time. ([CDR Rules][cdr-rules], rule 4.20(2); [CDS: 90-day notifications][cds-90-day]; [Judgement: one 90-day notification for each member with each due consent](#dr-1296))
- <a id="dr-1282"></a>**DR-1282** The 90-day notification names the brand, gives its accreditation number and states the use of the data, in the words of the consent page. ([CDS: 90-day notifications][cds-90-day]; [the use on the consent page](consent.md#dr-0810))
- <a id="dr-1283"></a>**DR-1283** For each consent that it lists, the 90-day notification gives the brand name of the bank, says that the consent is still current, and gives the date on which the use consent expires. For a consent whose collection [the bank ended](consent.md#dr-1243), it also says that the brand does not collect from the bank. ([CDS: 90-day notifications][cds-90-day]; [CDR Rules][cdr-rules], rule 4.20(2))
- <a id="dr-1284"></a>**DR-1284** The 90-day notification has a link to the consumer dashboard, and says that the member reviews and withdraws each consent there. ([CDS: 90-day notifications][cds-90-day]; [the withdrawal on the dashboard](consumer-dashboard.md#dr-1178))

## Sending and records

- <a id="dr-1285"></a>**DR-1285** The data recipient sends each email of this area to the email address of the member. ([CDS: CDR Receipts][cds-cdr-receipts]; [CDS: 90-day notifications][cds-90-day]; [the mail settings](email.md#dr-0500))
- <a id="dr-1286"></a>**DR-1286** The data recipient sends a CDR receipt in the request that records its consent or its withdrawal, after the stream records the fact. When it cannot send the receipt, the response does not change, and the span of the request records the failure. ([CDR Rules][cdr-rules], rule 4.18; [a failure of a different email](email.md#dr-0514); [Judgement: the receipts in the request, and the other emails from the job](#dr-1299))
- <a id="dr-1287"></a>**DR-1287** When the data recipient did not send an email of this area, it tries again within 5 minutes, and at each 5 minutes after, until it sends it. For example, a receipt whose send failed in the request goes after the mail server is available again. ([CDR Rules][cdr-rules], rule 4.18, rule 4.18A(2) and rule 4.20(2); [Judgement: the receipts in the request, and the other emails from the job](#dr-1299))
- <a id="dr-1288"></a>**DR-1288** After the data recipient sends an email of this area, the stream of each consent of the email records the notification: its kind and the time of the send. The kinds are the receipt of a consent, the receipt of a withdrawal, the collection expiry notification and the 90-day notification. ([CDR Rules][cdr-rules], rule 9.3(3) and rule 4.20(1)(b)(iii); [Judgement: a record of each notification in the stream of the consent](#dr-1298))
- <a id="dr-1289"></a>**DR-1289** The data recipient does not send an email of this area again when the stream of its consent records it. For example, a restart after a send gives no second receipt. ([Judgement: a record of each notification in the stream of the consent](#dr-1298))
- <a id="dr-1290"></a>**DR-1290** An email of this area contains no collected data, no member details and no identifier of a consent, an arrangement or an account. For example, it has no account name, no balance, no `cdr_arrangement_id` and no name of the member. ([CDR Rules][cdr-rules], Schedule 2, Part 2; [Judgement: only the items of the standards in each notification](#dr-1297))
- <a id="dr-1301"></a>**DR-1301** The subject of each email of this area says its kind, with no data of the consent. For example, "Your CDR receipt from Sorrel" or "Your data sharing with Sorrel is still on". ([the subject of an email](email.md#dr-0509); [Judgement: only the items of the standards in each notification](#dr-1297))
- <a id="dr-1341"></a>**DR-1341** Each date and time in an email of this area is in the time zone `Australia/Sydney`, with its offset from UTC at that instant in the format of the web app. For example, "30 November 2026, 7:00 pm UTC+11" or "28 February 2027". ([a time with its UTC offset](../../../web/packages/ui/design/content.md#ui-0147); [the format of the offset](../../../web/packages/ui/design/content.md#ui-0148); [Judgement: the times of an email in Sydney](#dr-1342))
- <a id="dr-1300"></a>**DR-1300** Telemetry: the span of each send of an email of this area has the kind and the outcome, for example `receipt_consent` or `collection_expiry`, and `failed`. It has no email address, no member ID and no consent ID. ([no personal information in telemetry](non-functional-requirements.md#dr-0002); [no CDR data in telemetry](non-functional-requirements.md#dr-0018))

## Judgements

### <a id="dr-1291"></a>DR-1291 A CDR receipt only for a consent with an authorisation

- Kind: gap
- Basis: Step 1. The accredited person gives the receipt as soon as practicable after the consumer gives or withdraws a consent ([CDR Rules][cdr-rules], rule 4.18). The receipt gives the expiry date of the consent ([CDS: CDR Receipts][cds-cdr-receipts]), and the expiry date is known only after the authorisation ([the expiry from the time of the authorisation](consent.md#dr-0834)).
- Reason: A receipt after the authorisation has each item of the standard. A receipt of a consent that the bank did not authorise tells the member about a consent with no effect, and the dashboard already shows it as "Not connected". The lab has invented members only.

### <a id="dr-1292"></a>DR-1292 One CDR receipt for the collection consent and the use consent

- Kind: choice
- Basis: Step 2. The DSB CX Guidelines permit a single CDR receipt for separate consents that the consumer gives in a single flow (4CM3.00.10) ([DSB CX Guidelines: Consent management (data recipient)][cx-consent-dr]). The brand asks for the two consents on one page ([Judgement: a collection consent and a use consent on one page](consent.md#dr-0850)).
- Reason: The two consents have the same bank, data and period, so two receipts repeat the same text. One withdrawal ends the two consents, so its receipt is also one email.

### <a id="dr-1293"></a>DR-1293 A collection expiry notification with no election to delete

- Kind: choice
- Basis: Step 1. The notification says that the consumer may make the election to delete under rule 4.16 ([CDR Rules][cdr-rules], rule 4.18A(2)(b)). Rule 4.16 does not apply to an accredited person with a general policy to delete redundant data ([CDR Rules][cdr-rules], rule 4.16(3); [Judgement: no election to delete, because the brand deletes all redundant data](consent.md#dr-0853)).
- Reason: The member has no election to make, so a statement of an election is not correct. The notification says that the brand deletes all redundant data, which gives the member the same information. The dashboard card of [the state "Ended by the bank"](consumer-dashboard.md#dr-1254) already gives the same facts, so the dashboard needs no other text.

### <a id="dr-1294"></a>DR-1294 A view of the dashboard page is a use of the dashboard

- Kind: choice
- Basis: Step 3.3. The 90-day clock restarts when the consumer last used their consumer dashboard ([CDR Rules][cdr-rules], rule 4.20(1)(b)(ii)). The rules do not say what a use is.
- Reason: On the dashboard page, the member sees each current consent, which is the purpose of the notification. A sign-in or a view of the home page does not show the consents. A time for each member is not a fact of one consent, so it is not an event.

### <a id="dr-1295"></a>DR-1295 A 90-day clock from the times of the consent, the dashboard and the notification

- Kind: choice
- Basis: Step 1. The rule applies when 90 days have elapsed since the latest of the consent, the last amendment, the last use of the dashboard and the last notification that the consent is still current ([CDR Rules][cdr-rules], rule 4.20(1)(b)). The data recipient has no amendment ([non-goals](README.md#non-goals)).
- Reason: 90 × 24 hours from a recorded time does not depend on a time zone or a change of daylight saving. The clock uses the times in the events ([the times of an event](consent.md#dr-0830)), so a test with a controlled clock proves it with no wait. A receipt and a collection expiry notification do not say that the consent is still current, so they do not restart the clock.

### <a id="dr-1296"></a>DR-1296 One 90-day notification for each member with each due consent

- Kind: choice
- Basis: Step 2. The DSB CX Guidelines say that a data recipient should give a consolidated notification when more than one consent meets rule 4.20(1) (4CM4.00.08) ([DSB CX Guidelines: Consent management (data recipient)][cx-consent-dr]).
- Reason: One email for each consent gives a member with many connections many emails on one day. A consent that is not due is not listed, so its clock does not restart before the rule applies.

### <a id="dr-1297"></a>DR-1297 Only the items of the standards in each notification

- Kind: choice
- Basis: Step 3.1. The CDS gives the items of a CDR receipt and of a 90-day notification ([CDS: CDR Receipts][cds-cdr-receipts]; [CDS: 90-day notifications][cds-90-day]), and rule 4.18A gives the items of its notification ([CDR Rules][cdr-rules], rule 4.18A(2)). The accredited data recipient protects CDR data ([CDR Rules][cdr-rules], Schedule 2, Part 2). An email can go to a mailbox that other persons read, and the lab sends it with no TLS ([production gaps](../../../docs/production-gaps.md)).
- Reason: The items of the standards describe the consent, not the data that the brand collected, so the email contains no CDR data. The member sees the data and the details on the dashboard, through the link. A name of the member adds personal information with no use.

### <a id="dr-1298"></a>DR-1298 A record of each notification in the stream of the consent

- Kind: choice
- Basis: Step 3.3. Rule 9.3(2) does not list the notifications to a consumer ([CDR Rules][cdr-rules], rule 9.3(2)). The 90-day clock needs the time of the last notification for each consent ([CDR Rules][cdr-rules], rule 4.20(1)(b)(iii)). Rules 4.18, 4.18A and 4.20 are civil penalty provisions.
- Reason: The stream then gives the due time of each email and the emails that the data recipient did not send, with no other table. The record has no personal information ([the content of an event](consent.md#dr-0829)), so it stays after the deletion, and it shows that the brand sent each notification. The [copy of the records](copy-of-the-records.md#dr-1328) shows it.

### <a id="dr-1299"></a>DR-1299 The receipts in the request, and the other emails from the job

- Kind: choice
- Basis: Step 3.3. The data recipient gives a CDR receipt and a collection expiry notification as soon as practicable ([CDR Rules][cdr-rules], rule 4.18 and rule 4.18A(2)). The CDR Arrangement Revocation endpoint records a notice only, and responds before the timeout of the bank ([the time limit of the endpoint](arrangement-revocation.md#dr-1234)). The data recipient ends the consents in a job each 5 minutes ([a revocation that is tried again](consent.md#dr-0922)).
- Reason: A receipt in the request is in the mail sink when the page of the member shows the result, so a browser test reads it with no wait. A collection expiry notification and a 90-day notification have no request of the member, so the job sends them. The same job sends each email that failed, so one mechanism gives each retry.

### <a id="dr-1342"></a>DR-1342 The times of an email in Sydney

- Kind: choice
- Basis: Step 3.3. A page shows a time in the time zone of the browser ([a time with its UTC offset](../../../web/packages/ui/design/content.md#ui-0147)), but an email has no browser. [ADR 0012][adr-0012] permits a different time zone where a person sees the time. The data recipient uses `Australia/Sydney` for [the age of a member](sign-up.md#dr-0357).
- Reason: One fixed Australian time zone gives the same email on each server. The UTC offset makes the time not ambiguous, also for a member in a different time zone, and it agrees with the times of the web app.

[adr-0012]: ../../../docs/adr/0012-utc-for-all-times.md
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-90-day]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_notification-standards_notifications-90-day-notifications
[cds-cdr-receipts]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_notification-standards_cdr-receipts
[cds-data-language]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-language-standards-common
[cx-consent-dr]: https://cx.dsb.gov.au/consent-management/consent-management-data-recipient
