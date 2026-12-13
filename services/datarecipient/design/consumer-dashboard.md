# Mock data recipient: Consumer dashboard

This area covers the web app's consumer dashboard: the page where a member sees every consent that they gave the brand and withdraws a current consent. [The consent area](consent.md#dr-1196) describes the effects of a withdrawal, and [the copy of the records](copy-of-the-records.md#dr-1303) describes the records that the member can get from the dashboard.

## Dashboard page

- <a id="dr-1155"></a>**DR-1155** The consumer dashboard is the web app's "Data sharing" page, where the member sees every consent that they gave the brand and withdraws a current consent. ([CDR Rules][cdr-rules], rule 1.14(1)(a), (b) and (c); [Judgement: a page "Data sharing" with a link in the header of each page](#dr-1186))
- <a id="dr-1156"></a>**DR-1156** The dashboard needs a session and the member details. ([every page with member data needs a session](sign-in.md#dr-0412); [the member details before every other page](sign-up.md#dr-0321))
- <a id="dr-1157"></a>**DR-1157** The dashboard shows the member's consents in two groups: the current consents first, then the ended consents. ([CDR Rules][cdr-rules], rule 1.14(3)(f) and (g); [Judgement: each consent on the dashboard, with no time limit](#dr-1187))
- <a id="dr-1158"></a>**DR-1158** Within each group, the newest consent comes first. The ended group has no time limit and no pages. ([Judgement: each consent on the dashboard, with no time limit](#dr-1187))
- <a id="dr-1159"></a>**DR-1159** When the member has no consent, the dashboard says that the member shares no data with the brand, and offers [the action to connect a bank](consent.md#dr-0800). ([CDR Rules][cdr-rules], rule 1.14(3))
- <a id="dr-1160"></a>**DR-1160** The dashboard shows each consent's state at the time the page is requested, so a page loaded after a collection run shows that run. ([CDR Rules][cdr-rules], rule 4.19(1) and rule 7.4(1))
- <a id="dr-1161"></a>**DR-1161** Each consent is a card with its bank's logo and brand name, a [status badge](../../../web/packages/ui/design/components.md#ui-0268), and its details in a [description list](../../../web/packages/ui/design/components.md#ui-0247). ([CDR Rules][cdr-rules], rule 1.14(1)(f) and rule 7.4(1)(c); [the design system's components](web-app.md#dr-0219))

## States of a consent

Each row gives one state of a consent, its group on the dashboard, its status badge text and the date that the card shows.

| ID | State | Group | Status | Date | Source |
|---|---|---|---|---|---|
| <a id="dr-1162"></a>**DR-1162** | The member agreed, and the authorisation flow is in progress | Current | Waiting for the bank | No expiry date. The card says that the date appears when the bank completes the connection. | [CDR Rules][cdr-rules], rule 1.14(3)(f); [expiry counted from the time of the authorisation](consent.md#dr-0834); [Judgement: a status for each state of a consent](#dr-1188) |
| <a id="dr-1163"></a>**DR-1163** | The bank granted the authorisation, and the connection does not need attention | Current | Active | The date on which the consent expires | [CDR Rules][cdr-rules], rule 1.14(3)(f); [Judgement: a status for each state of a consent](#dr-1188) |
| <a id="dr-1164"></a>**DR-1164** | The connection [needs attention](data-collection.md#dr-1020) | Current | Needs attention | The date on which the consent expires. The card also says that the bank stopped sharing. | [CDR Rules][cdr-rules], rule 1.14(3)(f); [Judgement: a connection that needs attention when the bank sends no notice](data-collection.md#dr-1053) |
| <a id="dr-1254"></a>**DR-1254** | The bank [ended the collection](consent.md#dr-1243), and the use consent is current | Current | Ended by the bank | The date on which the use consent expires. The card also says that the bank stopped sharing, and that the brand keeps the data until that date or until the member deletes it. | [CDR Rules][cdr-rules], rule 1.14(3)(f) and (g), and rule 4.14(3); [Judgement: the use consent stays current after a notice from the bank](consent.md#dr-1251); [Judgement: a status for each state of a consent](#dr-1188) |
| <a id="dr-1165"></a>**DR-1165** | The consent expired at the end of its sharing period | Ended | Expired | The date and time of the expiry | [CDR Rules][cdr-rules], rule 1.14(3)(g) and rule 4.14(1)(d); [Judgement: a status for each state of a consent](#dr-1188) |
| <a id="dr-1166"></a>**DR-1166** | The member withdrew the consent, on the dashboard or with [a replacement](authorisation.md#dr-0920) | Ended | Withdrawn | The date and time of the withdrawal | [CDR Rules][cdr-rules], rule 1.14(3)(g) and rule 4.14(1)(b); [Judgement: a replacement is a withdrawal on the dashboard](authorisation.md#dr-1205) |
| <a id="dr-1167"></a>**DR-1167** | The authorisation flow ended without authorisation | Ended | Not connected | The date and time at which the flow ended | [CDR Rules][cdr-rules], rule 1.14(3)(g); [Judgement: each consent on the dashboard, with no time limit](#dr-1187) |

## Details of a consent

These details apply to every consent, current and ended, unless the rule says otherwise.

- <a id="dr-1168"></a>**DR-1168** For each consent, the dashboard shows each data cluster in its scopes with its permissions, in the consent page's language, word for word. ([CDR Rules][cdr-rules], rule 1.14(3)(a); [CDS: Data Language Standards][cds-data-language]; [the consent page's data language](consent.md#dr-0806))
- <a id="dr-1169"></a>**DR-1169** For each consent, the dashboard shows how the data is used, in the consent page's words. ([CDR Rules][cdr-rules], rule 1.14(3)(b); [the use stated on the consent page](consent.md#dr-0810))
- <a id="dr-1170"></a>**DR-1170** For each consent, the dashboard shows the date and time at which the member agreed. ([CDR Rules][cdr-rules], rule 1.14(3)(c); [a date with a time](../../../web/packages/ui/design/content.md#ui-0155))
- <a id="dr-1171"></a>**DR-1171** For each consent, the dashboard says that the consent is for a period of time, and shows the sharing period that the member selected, for example "3 months (90 days)". ([CDR Rules][cdr-rules], rule 1.14(3)(d)(ii) and (e)(i); [the sharing periods](consent.md#dr-0818))
- <a id="dr-1172"></a>**DR-1172** For a consent with the status "Active", the dashboard says that the brand collects the data once a day, and again whenever the member asks for new data. For every other consent, it says that the brand does not collect the data. ([CDR Rules][cdr-rules], rule 1.14(3)(e)(ii); [the collection run schedule](data-collection.md#dr-1000))
- <a id="dr-1173"></a>**DR-1173** For each data cluster in a consent, the dashboard shows the date and time of the first and last successful collection run that fetched it, and the number of successful runs. ([CDR Rules][cdr-rules], rule 1.14(3)(e)(ii), rule 1.14(3)(h) and rule 7.4(1); [Judgement: the first and the last collection of each data cluster](#dr-1189))
- <a id="dr-1174"></a>**DR-1174** When no successful collection run has fetched a data cluster, the dashboard shows "No data collected" for it. ([CDR Rules][cdr-rules], rule 7.4(1); [Judgement: the first and the last collection of each data cluster](#dr-1189))
- <a id="dr-1175"></a>**DR-1175** For an ended consent, the dashboard shows the date and time at which the brand deleted the collected data. Before the deletion, it says that the brand deletes the data within 1 hour of the end. ([CDR Rules][cdr-rules], rule 1.18; [DSB CX Guidelines: Consent management (data recipient)][cx-consent-dr]; [the deletion when a consent ends](consent.md#dr-0835))
- <a id="dr-1255"></a>**DR-1255** For a consent whose collection the bank ended, the dashboard shows the date and time of the notice, even after the use consent ends. ([CDR Rules][cdr-rules], rule 1.14(3)(g) and rule 4.14(3))
- <a id="dr-1176"></a>**DR-1176** The dashboard offers no consent amendment and no election to delete redundant data. ([CDR Rules][cdr-rules], rule 1.14(1)(e) and rule 1.14(3)(i); [Judgement: no election to delete, because the brand deletes all redundant data](consent.md#dr-0853); [no amendment of a consent](README.md#non-goals))
- <a id="dr-1177"></a>**DR-1177** The dashboard says that the member can get copies of the records of their consents and collections at any time, at no cost, using [the copy of the records actions](copy-of-the-records.md#dr-1303) or by email to [the brand's contact address](web-app.md#dr-1206). ([CDR Rules][cdr-rules], rule 1.14(3A), rule 9.5(2) and rule 9.5(6); [Judgement: a JSON file and a printable page at once, with no approved form](copy-of-the-records.md#dr-1333); [Judgement: one contact address for the alternative method of withdrawal and the requests for records](#dr-1190))

## Withdrawal

- <a id="dr-1178"></a>**DR-1178** Each current consent has the action "Stop sharing", or "Delete data" when the bank ended the collection. An ended consent has no action. ([CDR Rules][cdr-rules], rule 1.14(1)(c) and rule 4.13(1)(a); [DSB CX Guidelines: Consent management (data recipient)][cx-consent-dr]; [Judgement: one withdrawal for the two consents of a connection](consent.md#dr-1202))
- <a id="dr-1179"></a>**DR-1179** Before a withdrawal, the web app asks the member to confirm it in a [confirmation dialog](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0293). ([CDR Rules][cdr-rules], rule 1.14(1)(d); [WCAG 2.2, SC 3.3.4][wcag-3-3-4])
- <a id="dr-1180"></a>**DR-1180** The dialog names the bank, says that the withdrawal cannot be reversed, and lists these consequences. ([CDR Rules][cdr-rules], rule 1.14(1)(d); [Judgement: the withdrawal message in the words of the brand](#dr-1191))
  - The brand stops collecting data from the bank at once.
  - The brand deletes the accounts, balances and transactions that it collected from the bank, within 1 hour.
  - The brand tells the bank to stop sharing.
  - To see the accounts again, the member connects the bank again with a new consent.
- <a id="dr-1256"></a>**DR-1256** For a consent whose collection the bank ended, the dialog lists only these consequences, and its action is "Delete data" with the danger variant. ([CDR Rules][cdr-rules], rule 1.14(1)(d); [Judgement: a delete action for a consent that the bank ended](#dr-1257))
  - The brand deletes the accounts, balances and transactions that it collected from the bank, within 1 hour.
  - To see the accounts again, the member connects the bank again with a new consent.
- <a id="dr-1181"></a>**DR-1181** The dialog has the actions "Stop sharing" and "Cancel". "Stop sharing" has the danger variant. ([the buttons in a confirmation dialog](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0294); [the danger variant for an action that cannot be reversed](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0297))
- <a id="dr-1182"></a>**DR-1182** When the member confirms, the data recipient [withdraws the consent](consent.md#dr-1196) of the session member, using the dashboard method. ([CDR Rules][cdr-rules], rule 4.13(1)(a))
- <a id="dr-1183"></a>**DR-1183** After a withdrawal, the dialog closes and a status message names the bank. The dashboard shows the consent in the ended group, with the focus on the page heading. ([CDR Rules][cdr-rules], rule 4.19(1); [WCAG 2.2, SC 4.1.3][wcag-4-1-3]; [focus after the control disappears](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0292))
- <a id="dr-1184"></a>**DR-1184** When the consent ended between the page load and the confirmation, the dialog says that the consent changed, and the web app then shows the dashboard's current state. ([the error in the dialog](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0299); [RFC 9110, section 15.5.10][rfc9110-409])
- <a id="dr-1185"></a>**DR-1185** When a withdrawal fails for any other reason, the dialog stays open and shows the error. The web app never resends a withdrawal by itself. ([the error in the dialog](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0299); [no automatic repeat of an action](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0301))

## API

- <a id="dr-1192"></a>**DR-1192** The API returns only the session member's consents. A withdrawal of another member's consent, or of a consent that does not exist, returns 404. ([OWASP ASVS 5.0, 8.2.2][asvs-v8]; [RFC 9110, section 15.5.5][rfc9110-404])
- <a id="dr-1193"></a>**DR-1193** The API refuses a withdrawal of an ended consent with 409 and a problem details body. ([RFC 9110, section 15.5.10][rfc9110-409]; [the problem details of each error](web-app.md#dr-0209))
- <a id="dr-1194"></a>**DR-1194** Each dashboard API response has `Cache-Control: no-store`. ([OWASP ASVS 5.0, 14.3.2][asvs-v14]; [no storing of responses that contain collected data](accounts-and-transactions.md#dr-1117))

## Telemetry

- <a id="dr-1195"></a>**DR-1195** Telemetry: no span, metric or log from the dashboard or a withdrawal contains a `cdr_arrangement_id`, a token or a collected data value. The consent ID is permitted. ([no personal information in telemetry](non-functional-requirements.md#dr-0002); [no CDR data in telemetry (ADR 0006)][adr-0006])

## Judgements

### <a id="dr-1186"></a>DR-1186 A page "Data sharing" with a link in the header of each page

- Kind: choice
- Basis: Step 3.3. The rules require the dashboard to be prominently displayed and readily accessible ([CDR Rules][cdr-rules], rule 1.14(1)(g)). The CDS Dashboard Standards apply to data holders only ([CDS: Data Holder Dashboards][cds-dashboard-standards]).
- Reason: A link in the header of every page for a signed-in member is always one step away. The bank site uses the same page name ([the data holder's dashboard](../../dataholder/design/consumer-dashboard.md#dh-1900)), so a lab user sees both sides of an arrangement under one name.

### <a id="dr-1187"></a>DR-1187 Each consent on the dashboard, with no time limit

- Kind: choice
- Basis: Step 2. The dashboard shows the details "for each consent", with the end time of a consent that is not current ([CDR Rules][cdr-rules], rule 1.14(3)). The DSB CX Guidelines apply the details to a consent that is not current as well ([DSB CX Guidelines: Consent management (data recipient)][cx-consent-dr]).
- Reason: A consent without authorisation is still a consent that the member gave, so it appears. A member has few consents, so the ended group needs no time limit and no pages, as on [the data holder's dashboard](../../dataholder/design/consumer-dashboard.md#dh-1906).

### <a id="dr-1188"></a>DR-1188 A status for each state of a consent

- Kind: choice
- Basis: Step 2. The DSB CX Guidelines permit a status for each consent, such as "active" or "expired" ([DSB CX Guidelines: Consent management (data recipient)][cx-consent-dr]). A status badge's text is always visible ([the status badge](../../../web/packages/ui/design/components.md#ui-0268)).
- Reason: A status tells the member at once which consents still share data. A replacement shows as "Withdrawn" because it is a withdrawal.

### <a id="dr-1189"></a>DR-1189 The first and the last collection of each data cluster

- Kind: choice
- Basis: Step 3.2. The dashboard shows what CDR data was collected, when, and from which participant ([CDR Rules][cdr-rules], rule 7.4(1)). For a data holder dashboard, the ACCC accepts the first and last date of a disclosure for each data cluster ([CDR Support: Privacy Safeguard 5 - dates on the consumer dashboards][support-dashboard-dates]; [CDR Support: Data Holder Dashboard data sharing display at data cluster level][support-dashboard-clusters]).
- Reason: A 12-month consent has about 365 runs, and listing each run makes the page too long for a phone. The stream keeps [each run](data-collection.md#dr-1015) as a record.

### <a id="dr-1190"></a>DR-1190 One contact address for the alternative method of withdrawal and the requests for records

- Kind: choice
- Basis: Step 1. The brand offers a simple alternative method of withdrawal and gives it effect within 2 business days ([CDR Rules][cdr-rules], rule 4.13(1)(b) and (2)). The dashboard tells the member how to ask for copies of records ([CDR Rules][cdr-rules], rule 1.14(3A)(b)). The data recipient has no operator interface ([non-goals](README.md#non-goals)).
- Reason: An email address is a simple method that any member can use, and one address for both requests is the least complex. Nobody acts on an email to the address in the lab ([production gaps](../../../docs/production-gaps.md)).

### <a id="dr-1191"></a>DR-1191 The withdrawal message in the words of the brand

- Kind: choice
- Basis: Step 3.1. The dashboard shows a message about the consequences of a withdrawal "in accordance with the data standards" ([CDR Rules][cdr-rules], rule 1.14(1)(d)). The CDS Withdrawal Standards for a data recipient apply only to a brand without a general policy to delete redundant data, and to a disclosure consent ([CDS: Withdrawal Standards][cds-withdrawal-standards]). The brand deletes all redundant data ([no election to delete](consent.md#dr-0853)).
- Reason: No standard supplies the words for this brand, so the dialog states the consequences in plain language. They match the consequences in [the CDR policy](web-app.md#dr-1208).

### <a id="dr-1257"></a>DR-1257 A delete action for a consent that the bank ended

- Kind: choice
- Basis: Step 3.1. The dashboard lets the consumer withdraw each current consent, with a message about the consequences ([CDR Rules][cdr-rules], rule 1.14(1)(c) and (d)). After a notice from the bank, only the use consent is current ([the bank ending the collection](consent.md#dr-1243)).
- Reason: The bank has already stopped sharing, so "Stop sharing" does not say what the action does. The only effect is deleting the data, so the action and the dialog say so.

[adr-0006]: ../../../docs/adr/0006-telemetry.md
[asvs-v8]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x17-V8-Authorization.md
[asvs-v14]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x23-V14-Data-Protection.md
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-dashboard-standards]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_dashboard-standards_data-holder-dashboards
[cds-data-language]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-language-standards-common
[cds-withdrawal-standards]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#withdrawal-standards
[cx-consent-dr]: https://cx.dsb.gov.au/consent-management/consent-management-data-recipient
[rfc9110-404]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.5
[rfc9110-409]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.10
[support-dashboard-clusters]: https://cdr-support.zendesk.com/hc/en-us/articles/4920717853327
[support-dashboard-dates]: https://cdr-support.zendesk.com/hc/en-us/articles/5333587630095
[wcag-3-3-4]: https://www.w3.org/TR/WCAG22/#error-prevention-legal-financial-data
[wcag-4-1-3]: https://www.w3.org/TR/WCAG22/#status-messages
