# Mock data holder: Consumer dashboard

This area covers the consumer dashboard on the online bank site, where a consumer sees and withdraws each authorisation. The dashboard is the online service of rule 1.15 of the CDR Rules.

## Dashboard page

- <a id="dh-1900"></a>**DH-1900** The consumer dashboard is the online bank site's "Data sharing" page. On it, the consumer sees each authorisation they gave to the brand and can withdraw any of them. ([CDR Rules][cdr-rules], rule 1.15(1))
- <a id="dh-1901"></a>**DH-1901** The dashboard requires a session. ([the sign-in page for a page that requires a session](online-bank-site-sign-in.md#dh-2027))
- <a id="dh-1902"></a>**DH-1902** The dashboard's title is "Data sharing - <brand name> online banking". ([the title of each page of the site](online-bank-site.md#dh-1831))
- <a id="dh-1903"></a>**DH-1903** The dashboard shows each arrangement of the session's customer. ([CDR Rules][cdr-rules], rule 1.15(3))
- <a id="dh-1904"></a>**DH-1904** The dashboard shows the current arrangements first, then the ended arrangements in a separate group. ([CDR Rules][cdr-rules], rule 1.15(3)(d) and (e); [CDR Support: Dashboards][support-dashboards]; [Judgement: ended authorisations in a separate group with no time limit](#dh-1950))
- <a id="dh-1905"></a>**DH-1905** In each group, the arrangement with the newest confirmation is first. ([Judgement: ended authorisations in a separate group with no time limit](#dh-1950))
- <a id="dh-1906"></a>**DH-1906** The ended arrangements group has no time limit and no pagination. ([Judgement: ended authorisations in a separate group with no time limit](#dh-1950))
- <a id="dh-1907"></a>**DH-1907** An arrangement counts as ended after an [event that ends it](end-of-an-arrangement.md#dh-0900), and from the [end of its sharing](authorisation.md#dh-0834) onward, as in the operator console. For example, an arrangement with a sharing duration of 0 is in the ended group 5 minutes after the confirmation. ([CDR Rules][cdr-rules], rule 1.15(3)(e))
- <a id="dh-1908"></a>**DH-1908** When the customer has no arrangements, the dashboard says that the customer shares no data under the Consumer Data Right. ([CDR Rules][cdr-rules], rule 1.15(3))
- <a id="dh-1909"></a>**DH-1909** A customer with no open account sees the same dashboard. ([CDR Support: Closed accounts in the banking and non-bank lenders sectors][support-closed-accounts]; [Judgement: the same dashboard for a customer with no open account](#dh-1951))

## Arrangements on the dashboard

- <a id="dh-1910"></a>**DH-1910** For each arrangement, the dashboard shows the data recipient: the software product's name (`client_name`), the brand name (`org_name`) and, when the arrangement has one, the legal entity name. ([CDR Rules][cdr-rules], rule 1.15(3) and rule 7.9(1); [the names that an arrangement records](authorisation.md#dh-0829))
- <a id="dh-1911"></a>**DH-1911** For each arrangement, the dashboard shows each data cluster for its scopes, with its permissions, in the authorisation page's language word for word. ([CDS: Data Language Standards][cds-data-language]; [the data language on the authorisation page](authorisation.md#dh-0803))
- <a id="dh-1912"></a>**DH-1912** For each arrangement, the dashboard shows its accounts, each with its display name and masked number. ([CDR Rules][cdr-rules], rule 1.15(3))
- <a id="dh-1913"></a>**DH-1913** A closed account in an arrangement shows its closed status. ([CDR Support: Closed accounts in the banking and non-bank lenders sectors][support-closed-accounts]; [Judgement: a closed account stays in its arrangements](banking-apis.md#dh-1160))
- <a id="dh-1914"></a>**DH-1914** For each arrangement, the dashboard shows the confirmation date. ([CDR Rules][cdr-rules], rule 1.15(3))
- <a id="dh-1915"></a>**DH-1915** For each arrangement, the dashboard shows the period, either one occasion or the duration, as on the [authorisation page](authorisation.md#dh-0811). ([CDR Rules][cdr-rules], rule 1.15(3))
- <a id="dh-1916"></a>**DH-1916** For a current arrangement, the dashboard shows the date the sharing ends. ([CDR Rules][cdr-rules], rule 1.15(3))
- <a id="dh-1917"></a>**DH-1917** For an ended arrangement, the dashboard shows the date it ended: the time of the event that ended it, or the end of its sharing. ([CDR Rules][cdr-rules], rule 1.15(3)(e); [Judgement: ended authorisations in a separate group with no time limit](#dh-1950))
- <a id="dh-1918"></a>**DH-1918** The dashboard does not show why or how an arrangement ended. ([CDR Support: Consumer Dashboard - revoked and expired consents][support-withdrawal-method]; [CDR Support: Dashboards][support-dashboards]; [Judgement: ended authorisations in a separate group with no time limit](#dh-1950))
- <a id="dh-1919"></a>**DH-1919** For each data cluster, the dashboard shows the dates of the first and last disclosure, from the [record of disclosures](banking-apis.md#dh-1110). This applies to ended arrangements too. ([CDR Support: Privacy Safeguard 5 - dates on the consumer dashboards][support-dashboard-dates]; [CDR Support: Data Holder Dashboard data sharing display at data cluster level][support-dashboard-clusters])
- <a id="dh-1920"></a>**DH-1920** When a data cluster has no disclosure, the dashboard shows "No data shared" for it. ([CDR Support: Data Holder Dashboard data sharing display at data cluster level][support-dashboard-clusters])
- <a id="dh-1921"></a>**DH-1921** For each arrangement, the dashboard shows this CDS message about how the data is handled, with the data recipient's brand name in place of each data recipient name. ([CDS: Dashboard Standards][cds-dashboard-standards]; [Judgement: the suggested text of the CDS messages, with no paraphrase](#dh-1952))
  - "You should check with <data recipient brand name> for more information on how they are handling your data, and for any other permissions you may have given them. See <data recipient brand name>'s CDR policy or their Dashboard for more information."
- <a id="dh-1922"></a>**DH-1922** The dashboard shows no accreditation number. ([CDR Support: Dashboards][support-dashboards]; [Judgement: no accreditation number on the dashboard](#dh-1953))
- <a id="dh-1923"></a>**DH-1923** The dashboard shows no CDR receipt and no authorisation amendment. ([the non-goals of the data holder](README.md#non-goals))

## Withdrawal

- <a id="dh-1924"></a>**DH-1924** Each current arrangement has the action "Stop sharing", and an ended arrangement has no action. ([CDR Rules][cdr-rules], rule 1.15(1)(c); [CX Guidelines: Withdrawal][cx-withdrawal]; [the withdrawal on the dashboard](end-of-an-arrangement.md#dh-0912))
- <a id="dh-1925"></a>**DH-1925** Before withdrawing, the site asks the consumer to confirm in a dialog. ([CDR Rules][cdr-rules], rule 1.15(1)(e); [WCAG 2.2, SC 3.3.4][wcag-3-3-4]; [Judgement: a confirmation dialog before a withdrawal](#dh-1954))
- <a id="dh-1926"></a>**DH-1926** The dialog names the software product and the data recipient's brand name. ([Judgement: a confirmation dialog before a withdrawal](#dh-1954))
- <a id="dh-1927"></a>**DH-1927** The dialog says that sharing stops at once, that the withdrawal cannot be reversed, and that the brand notifies the data recipient. ([the effect at the time of the request](end-of-an-arrangement.md#dh-0915); [Judgement: a confirmation dialog before a withdrawal](#dh-1954))
- <a id="dh-1928"></a>**DH-1928** The dialog has the actions "Stop sharing" and "Cancel". ([CX Guidelines: Withdrawal][cx-withdrawal]; [Judgement: a confirmation dialog before a withdrawal](#dh-1954))
- <a id="dh-1929"></a>**DH-1929** The dialog shows these two CDS messages, with the data recipient's brand name in place of the data recipient's name. ([CDS: Withdrawal Standards][cds-withdrawal-standards]; [CDR Rules][cdr-rules], rule 1.15(1)(d); [the withdrawal messages only on the dashboard](end-of-an-arrangement.md#dh-0914); [Judgement: the suggested text of the CDS messages, with no paraphrase](#dh-1952))
  - "You should check with <data recipient brand name> before you stop sharing to understand the consequences."
  - "CDR data is either deleted or de-identified when it is no longer required."
- <a id="dh-1930"></a>**DH-1930** When the consumer confirms, the data holder withdraws the arrangement for the session's customer, using the method `CONSUMER_DASHBOARD`. ([each withdrawal's method](end-of-an-arrangement.md#dh-0917); [the same effects as an operator withdrawal](end-of-an-arrangement.md#dh-0916); [Judgement: the withdrawal uses the use case of the operator](online-bank-site-api.md#dh-1798))
- <a id="dh-1931"></a>**DH-1931** After a withdrawal, the dialog closes and a status message names the software product. ([WCAG 2.2, SC 4.1.3][wcag-4-1-3]; [CX Guidelines: Withdrawal][cx-withdrawal])
- <a id="dh-1932"></a>**DH-1932** After a withdrawal, the site shows the dashboard with focus on its heading, and the arrangement is in the ended group. ([CDR Rules][cdr-rules], rule 4.27; [WCAG 2.2, SC 4.1.3][wcag-4-1-3])
- <a id="dh-1933"></a>**DH-1933** When the arrangement ended between the read and the confirmation, the dialog says that the sharing changed, and the site then shows the current state. ([the response to withdrawing an ended arrangement](online-bank-site-api.md#dh-1770))
- <a id="dh-1934"></a>**DH-1934** When a withdrawal fails for any other reason, the dialog stays open and shows the error. ([WCAG 2.2, SC 3.3.1][wcag-3-3-1])
- <a id="dh-1935"></a>**DH-1935** The site never resends a withdrawal by itself. ([RFC 9110, section 9.2.2][rfc9110-idempotent])
- <a id="dh-1936"></a>**DH-1936** After a withdrawal, the data holder sends the consumer no email or CDR receipt. ([Judgement: no email other than the OTP email](consumer-authentication.md#dh-1287))

## Telemetry

- <a id="dh-1940"></a>**DH-1940** Telemetry: no span, metric or log for listing the dashboard's arrangements, for a withdrawal on the site or for recording a disclosure contains any of these values. ([no personal information in telemetry](non-functional-requirements.md#dh-0008); [Judgement: no product ID and no data recipient name in the telemetry of the site](online-bank-site.md#dh-1894))
  - the customer number
  - an arrangement ID
  - the software product's name
  - a data recipient's brand name or legal entity name
  - a data cluster
  - a disclosure time

## Judgements

### <a id="dh-1950"></a>DH-1950 Ended authorisations in a separate group with no time limit

- Kind: choice
- Basis: Step 2. Rule 1.15(3)(e) requires the end time of an authorisation that is not current ([CDR Rules][cdr-rules]). The ACCC says that the dashboard need not show the method or reason ([CDR Support: Consumer Dashboard - revoked and expired consents][support-withdrawal-method], [CDR Support: Dashboards][support-dashboards]).
- Reason: The site's accounts page shows closed accounts the same way. A customer has few arrangements, so the group needs no time limit or pagination.

### <a id="dh-1951"></a>DH-1951 The same dashboard for a customer with no open account

- Kind: choice
- Basis: Step 2. The ACCC says that the obligation to provide a dashboard ends when the consumer is no longer eligible ([CDR Support: Closed accounts in the banking and non-bank lenders sectors][support-closed-accounts]). No rule forbids providing a dashboard after that point.
- Reason: The same dashboard is the simplest solution, and the consumer sees the authorisations that ended when the account closed.

### <a id="dh-1952"></a>DH-1952 The suggested text of the CDS messages, with no paraphrase

- Kind: choice
- Basis: Step 1. The CDS requires the messages, and lets the data holder use or paraphrase the suggested text ([CDS: Dashboard Standards][cds-dashboard-standards], [CDS: Withdrawal Standards][cds-withdrawal-standards]).
- Reason: The suggested text needs no review and a test can check it. The brand name is the name by which the consumer knows the data recipient best.

### <a id="dh-1953"></a>DH-1953 No accreditation number on the dashboard

- Kind: choice
- Basis: Step 2. The ACCC only recommends showing the accreditation number on the dashboard ([CDR Support: Dashboards][support-dashboards]).
- Reason: The data holder does not read participant data from the Register ([Judgement: three data recipient names from the registration on the authorisation page](authorisation.md#dh-0850)). The sources define no data standard or Register entry for rule 1.15(1)(bb) or rule 7.9(1)(c).

### <a id="dh-1954"></a>DH-1954 A confirmation dialog before a withdrawal

- Kind: choice
- Basis: Step 3.2. A withdrawal cannot be reversed ([WCAG 2.2, SC 3.3.4][wcag-3-3-4]), and the CDS messages are "part of the withdrawal process" ([CDS: Withdrawal Standards][cds-withdrawal-standards]). The CX Guidelines suggest positive friction and the words "Stop sharing" ([CX Guidelines: Withdrawal][cx-withdrawal]).
- Reason: Two steps prevent an accidental withdrawal, and the withdrawal stays simpler than the authorisation, which needs a customer number, an OTP and a confirmation ([CDR Rules][cdr-rules], rule 1.15(1)(e)).

[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-data-language]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-language-standards-common
[cds-dashboard-standards]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_dashboard-standards_data-holder-dashboards
[cds-withdrawal-standards]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#withdrawal-standards
[cx-withdrawal]: https://cx.dsb.gov.au/consent-management/consent-management-data-holder/withdrawal/cx-guidelines
[support-closed-accounts]: https://cdr-support.zendesk.com/hc/en-us/articles/14519397304079
[support-dashboards]: https://cdr-support.zendesk.com/hc/en-us/articles/6140622825231
[support-withdrawal-method]: https://cdr-support.zendesk.com/hc/en-us/articles/4411292647823
[support-dashboard-dates]: https://cdr-support.zendesk.com/hc/en-us/articles/5333587630095
[support-dashboard-clusters]: https://cdr-support.zendesk.com/hc/en-us/articles/4920717853327
[rfc9110-idempotent]: https://www.rfc-editor.org/rfc/rfc9110#section-9.2.2
[wcag-3-3-1]: https://www.w3.org/TR/WCAG22/#error-identification
[wcag-3-3-4]: https://www.w3.org/TR/WCAG22/#error-prevention-legal-financial-data
[wcag-4-1-3]: https://www.w3.org/TR/WCAG22/#status-messages
