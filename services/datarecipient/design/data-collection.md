# Mock data recipient: Data collection

This area covers a connection's collection runs: when they happen, the calls to the bank, how the collected data is stored, the record of each run and what happens when a run fails. A collection run is one set of calls to the bank that fetches a connection's current data.

## Schedule

- <a id="dr-1000"></a>**DR-1000** Each current connection has one scheduled collection run a day, in the low traffic period (00:00 to 06:00 in the time zone `Australia/Sydney`). ([CDS: Data Recipient Requirements][cds-dr-requirements]; [CDS: NFRs, Definitions][cds-definitions]; [Judgement: one scheduled run each day in the low traffic period](#dr-1050))
- <a id="dr-1001"></a>**DR-1001** Each connection has its own scheduled run time, at a random offset in the low traffic period, and the time does not change for the life of the connection. ([CDS: Data Recipient Requirements][cds-dr-requirements]; [Judgement: one scheduled run each day in the low traffic period](#dr-1050))
- <a id="dr-1002"></a>**DR-1002** A scheduled run is unattended, so its calls carry no `x-fapi-customer-ip-address` or `x-cds-client-headers`. ([the headers of a call with no customer present](../../../pkg/cdrclient/DESIGN.md#cdrc-0093))
- <a id="dr-1003"></a>**DR-1003** After a new connection, the data recipient starts the first collection run at once, and that run is customer present. ([CDS: NFRs, Definitions][cds-definitions])
- <a id="dr-1004"></a>**DR-1004** Each account page of a connection has an action to get the connection's new data, which starts a customer present collection run. ([CDS: NFRs, Definitions][cds-definitions]; [Judgement: a run that the member starts, at most each 15 seconds](#dr-1051))
- <a id="dr-1005"></a>**DR-1005** When a customer present run of the connection started less than 15 seconds earlier, the data recipient starts no run, and the page says when the member can next get new data. ([Judgement: a run that the member starts, at most each 15 seconds](#dr-1051))
- <a id="dr-1345"></a>**DR-1345** Each account page also has an action to get all the connection's transactions. Like [the action to get new data](#dr-1004), it starts a customer present run with [the same limit](#dr-1005). Like [the first run](#dr-1011), the run calls Get Transactions For Account with no `oldest-time`, and it replaces each account's stored transactions. ([CDS: Get Transactions For Account][cds-get-transactions]; [Judgement: a run that the member starts, at most each 15 seconds](#dr-1051))
- <a id="dr-1006"></a>**DR-1006** The calls of a customer present run carry `x-fapi-customer-ip-address` and `x-cds-client-headers` taken from the member's request. The `x-cds-client-headers` contains only [the headers that the library permits](../../../pkg/cdrclient/DESIGN.md#cdrc-0093), so it never contains the session cookie. ([CDS: HTTP Headers][cds-http-headers])
- <a id="dr-1007"></a>**DR-1007** Each call of a run carries `x-fapi-auth-date` with the time of the member's last sign-in. The data recipient stores that time with the member, so a restart does not change it. ([CDS: HTTP Headers][cds-http-headers])
- <a id="dr-1008"></a>**DR-1008** A connection has one run at a time. While a run is in progress, a request for a new run starts none. ([CDS: Data Recipient Requirements][cds-dr-requirements])

## Calls of a run

- <a id="dr-1009"></a>**DR-1009** A run starts with [a refresh of the access token](../../../pkg/cdrclient/DESIGN.md#cdrc-0085), except the first run, which uses the access token from the token response. ([CDS: Refresh Token][cds-refresh-token]; [CDS: Token Expiry][cds-token-expiry])
- <a id="dr-1010"></a>**DR-1010** A run calls these bank endpoints, each with the page size 1000. It calls Get Transactions For Account for each account only when the consent has `bank:transactions:read`. ([CDS: Endpoint Version Schedule][cds-version-schedule]; [CDS: Pagination][cds-pagination]; [one version per endpoint](../../../pkg/cdrclient/DESIGN.md#cdrc-0090))

  | Endpoint | `x-v` |
  |---|---|
  | [Get Accounts][cds-get-accounts] | 3 |
  | [Get Bulk Balances][cds-get-bulk-balances] | 2 |
  | [Get Transactions For Account][cds-get-transactions] | 2 |

- <a id="dr-1011"></a>**DR-1011** The first run of a connection calls Get Transactions For Account with no `oldest-time`, so the bank applies its default window of 90 days. ([CDS: Get Transactions For Account][cds-get-transactions]; [Judgement: a first window of 90 days, and later windows with an overlap of 7 days](#dr-1052))
- <a id="dr-1012"></a>**DR-1012** A later run calls Get Transactions For Account with an `oldest-time` 7 days before the last successful run started. ([CDS: Get Transactions For Account][cds-get-transactions]; [Judgement: a first window of 90 days, and later windows with an overlap of 7 days](#dr-1052))
- <a id="dr-1013"></a>**DR-1013** Performance: an unattended run makes at most 100 calls with each access token and at most 5 calls a second. When the run needs more calls, it refreshes the access token before the next call. ([CDS: Traffic Thresholds][cds-traffic-thresholds])

## Storage of the collected data

- <a id="dr-1014"></a>**DR-1014** The data recipient stores the collected accounts, balances and transactions in tables keyed by consent ID, not in the events. ([no CDR data in an event](consent.md#dr-0829); [CDR Rules][cdr-rules], rule 1.18)
- <a id="dr-1017"></a>**DR-1017** After a successful run, the connection's stored accounts and balances are those from the run. The data recipient deletes the stored data of any account that the Get Accounts response lacks. ([CDR Rules][cdr-rules], rule 1.18 and rule 7.13)
- <a id="dr-1018"></a>**DR-1018** After a successful run, an account's stored transactions inside the run's window are those from the run, and the data recipient keeps the stored transactions from before the window. ([Judgement: a first window of 90 days, and later windows with an overlap of 7 days](#dr-1052))
- <a id="dr-1019"></a>**DR-1019** A failed run changes no stored data. ([Judgement: a failed run keeps the data and waits for the next run](#dr-1054))

## Record of a run

- <a id="dr-1015"></a>**DR-1015** The consent's stream records each successful run with its start time, end time, trigger, and the number of accounts and transactions that it fetched. The trigger is one of `first`, `scheduled` and `member`. ([CDR Rules][cdr-rules], rule 9.3(2)(e) and rule 9.3(3); [Judgement: one stream for each consent, with one event for each collection run](consent.md#dr-0856))
- <a id="dr-1016"></a>**DR-1016** The consent's stream records each failed run with its start time, end time, trigger and one of these reasons. ([CDR Rules][cdr-rules], rule 9.3(2)(e); [Judgement: one business fact for each event type (ADR 0021)][adr-0021])
  - `arrangement_ended`: [the arrangement ended](#dr-1020)
  - `software_product_not_active`: the bank refused the software product with `unauthorized_client` or `urn:au-cds:error:cds-all:Authorisation/AdrStatusNotActive`
  - `bank_unavailable`: the bank did not answer before the run's time limit, or returned a status of 500 or more
  - `response_not_valid`: a response was not valid for the CDS, or the bank returned a status of 400 to 499 that no other reason covers

## Failure of a run

- <a id="dr-1020"></a>**DR-1020** The arrangement ended when the token endpoint returns `invalid_grant`, or when a resource call returns 403 with `urn:au-cds:error:cds-all:Authorisation/RevokedConsent`. The connection then needs attention. ([CDS: Error Codes][cds-error-codes]; [the grant ended](../../../pkg/cdrclient/DESIGN.md#cdrc-0086); [Judgement: a connection that needs attention when the bank sends no notice](#dr-1053))
- <a id="dr-1021"></a>**DR-1021** A connection that needs attention has no more scheduled runs, and its account pages offer no action to get new data. ([Judgement: a connection that needs attention when the bank sends no notice](#dr-1053))
- <a id="dr-1022"></a>**DR-1022** The home page shows a connection that needs attention with a message that the bank stopped sharing, and the offer to [connect the bank again](authorisation.md#dr-0919). ([Judgement: a connection that needs attention when the bank sends no notice](#dr-1053))
- <a id="dr-1023"></a>**DR-1023** After a run fails for any other reason, the data recipient makes no new attempt before the next scheduled run, but the member can start a run. ([CDS: Data Recipient Requirements][cds-dr-requirements]; [Judgement: a failed run keeps the data and waits for the next run](#dr-1054))
- <a id="dr-1024"></a>**DR-1024** When a run that the member started fails, the account page says that the brand could not get new data from the bank, and shows the data from the last successful run. ([Judgement: a failed run keeps the data and waits for the next run](#dr-1054))
- <a id="dr-1025"></a>**DR-1025** No collection run starts for a consent whose collection consent ended, for example after a withdrawal, a notice from the bank or the expiry time. ([CDR Rules][cdr-rules], rule 4.3(4) and rule 4.14(1))

## Judgements

### <a id="dr-1050"></a>DR-1050 One scheduled run each day in the low traffic period

- Kind: choice
- Basis: Step 1. Data recipients schedule unattended calls outside the high traffic period (6am to midnight) and avoid short bursts ([CDS: Data Recipient Requirements][cds-dr-requirements]; [CDS: NFRs, Definitions][cds-definitions]). Unattended traffic has a threshold of 20 sessions a day for each customer and software product ([CDS: Traffic Thresholds][cds-traffic-thresholds]). The CDS names no time zone for the period.
- Reason: One run a day is far below the threshold, and it produces a record of about 365 runs in a 12-month consent. Most lab users and banks are in the eastern states, so the period is in Sydney time. A random time for each connection avoids a burst at midnight.

### <a id="dr-1051"></a>DR-1051 A run that the member starts, at most each 15 seconds

- Kind: choice
- Basis: Step 3.3. The CDS sets no daily session limit for customer present traffic ([CDS: Traffic Thresholds][cds-traffic-thresholds]), and asks data recipients to minimise traffic to data holders ([CDS: Data Recipient Requirements][cds-dr-requirements]).
- Reason: A member who made a payment wants to see it, so the app lets the member ask for new data. A limit of one run every 15 seconds stops bursts of runs from repeated clicks. A lab user can also add a test transaction dated before the next run's window, so the action to get all transactions fetches the first run's window again. A longer limit would make a lab user, who creates test transactions at the bank and wants to see them at once, wait for no benefit, because a lab bank has no other traffic.

### <a id="dr-1052"></a>DR-1052 A first window of 90 days, and later windows with an overlap of 7 days

- Kind: choice
- Basis: Step 3.2. With no `oldest-time`, Get Transactions For Account returns the 90 days before `newest-time` ([CDS: Get Transactions For Account][cds-get-transactions]). A pending transaction can change or become posted after the last run. The collection covers a period no longer than the use needs ([CDR Rules][cdr-rules], rule 1.8(1)(b)).
- Reason: The bank's default window is enough to show recent spending, so the first run asks for no more. A 7-day overlap fetches every change to a recent transaction again, and replacing the window removes a pending transaction that is absent from the new response.

### <a id="dr-1053"></a>DR-1053 A connection that needs attention when the bank sends no notice

- Kind: choice
- Basis: Step 3.3. When a data holder notifies the withdrawal of an authorisation, the collection consent expires ([CDR Rules][cdr-rules], rule 4.14(3)), and the data recipient [accepts the notice](arrangement-revocation.md#dr-1232). A notice can fail with no retry ([the data holder's failed notice](../../dataholder/design/end-of-an-arrangement.md#dh-0935)), and a data holder from another team might send none.
- Reason: An error at the token endpoint or a revoked consent shows that the arrangement ended, but it is not the notice that the rule describes. The data recipient stops the collection and keeps the consent, and the member withdraws the consent on the dashboard or connects the bank again.

### <a id="dr-1054"></a>DR-1054 A failed run keeps the data and waits for the next run

- Kind: choice
- Basis: Step 1. Data recipients design their services to be resilient when a data holder refuses a call ([CDS: Data Recipient Requirements][cds-dr-requirements]).
- Reason: The data from the last successful run is still the best data that the member has. An immediate retry adds traffic to a bank that has a problem, and the member can start a run.

[adr-0021]: ../../../docs/adr/0021-record-one-business-fact-in-each-event-type.md
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-definitions]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#definitions
[cds-dr-requirements]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-recipient-requirements
[cds-error-codes]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-codes
[cds-get-accounts]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-accounts
[cds-get-bulk-balances]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-bulk-balances
[cds-get-transactions]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-transactions-for-account
[cds-http-headers]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#http-headers
[cds-pagination]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#pagination
[cds-refresh-token]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#refresh-token
[cds-token-expiry]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#token-expiry
[cds-traffic-thresholds]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#traffic-thresholds
[cds-version-schedule]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#endpoint-version-schedule
