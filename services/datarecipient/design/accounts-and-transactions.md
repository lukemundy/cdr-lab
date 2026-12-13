# Mock data recipient: Accounts and transactions

This area covers the web app pages that show the collected data: the member's connections on the home page, the accounts and their balances, and an account's transactions. Each page shows only data that the data recipient has collected and stored, and no page calls a bank.

## Home page

- <a id="dr-1100"></a>**DR-1100** When the member has no connection, the home page says that the member has no connected bank, and offers [the action to connect a bank](consent.md#dr-0800). ([Judgement: a landing page that says what the app does](web-app.md#dr-0252))
- <a id="dr-1101"></a>**DR-1101** When the member has connections, the home page shows each connection with its bank's logo and brand name, newest connection first. ([Judgement: the collected data in the web app only](#dr-1150))
- <a id="dr-1102"></a>**DR-1102** For each connection, the home page shows the time of the last successful collection run and the consent's expiry date. ([CDR Rules][cdr-rules], rule 4.14(1)(d); [a time in the browser's time zone](../../../web/packages/ui/design/content.md#ui-0147))
- <a id="dr-1103"></a>**DR-1103** While the first run of a connection is in progress, the connection shows that the brand is fetching the data. ([the loading state](../../../web/packages/ui/design/components.md#ui-0275))
- <a id="dr-1104"></a>**DR-1104** For each connection, the home page lists each collected account with its display name, product category label, current balance and available balance. ([CDS: BankingAccountV3][cds-schema-account]; [CDS: BankingBalance][cds-schema-balance]; [the consent's data cluster](consent.md#dr-0807))
- <a id="dr-1105"></a>**DR-1105** The home page does not show a connection whose use consent ended, for example after a withdrawal. ([the deletion when a consent ends](consent.md#dr-0835); [both consents ending at a withdrawal](consent.md#dr-1196))
- <a id="dr-1258"></a>**DR-1258** For a connection whose collection [the bank ended](consent.md#dr-1243), the home page shows the accounts with a message that the bank stopped sharing, and a link to the dashboard. The account pages offer no action to get new data. ([CDR Rules][cdr-rules], rule 4.14(3) and rule 4.19(1); [Judgement: the use consent stays current after a notice from the bank](consent.md#dr-1251))
- <a id="dr-1106"></a>**DR-1106** Each account on the home page links to that account's page. ([Judgement: the collected data in the web app only](#dr-1150))

## Page of an account

- <a id="dr-1107"></a>**DR-1107** The account page shows the home page fields for that account, its bank's brand name, and the action to get new data for [its connection](data-collection.md#dr-1004). ([Judgement: the collected data in the web app only](#dr-1150))
- <a id="dr-1108"></a>**DR-1108** When the connection's consent has `bank:transactions:read`, the account page lists its collected transactions. Without that scope, the page says that the member did not share this bank's transactions. ([the transaction cluster is optional](consent.md#dr-0808))
- <a id="dr-1109"></a>**DR-1109** The transactions are in order of effective time, newest first. The effective time is the `postingDateTime`, or the `executionDateTime` when the transaction has no `postingDateTime`. ([the effective time of a transaction](../../dataholder/design/banking-apis.md#dh-1082); [CDS: BankingTransactionV2][cds-schema-transaction]; [Judgement: the data holder's order and page size](#dr-1151))
- <a id="dr-1110"></a>**DR-1110** For each transaction, the page shows the date of its effective time, its description and its signed amount. A pending transaction also shows "Pending". ([CDS: BankingTransactionV2][cds-schema-transaction]; [the transactions on the online bank site](../../dataholder/design/online-bank-site-accounts.md#dh-2206))
- <a id="dr-1111"></a>**DR-1111** The page shows 25 transactions at a time, with [pagination](../../../web/packages/ui/design/components.md#ui-0266) below the list. ([CDS: Pagination][cds-pagination]; [Judgement: the data holder's order and page size](#dr-1151))
- <a id="dr-1112"></a>**DR-1112** When the account has no collected transaction, the page says that the bank returned no transactions for the collection period. ([the empty state](../../../web/packages/ui/design/components.md#ui-0275))
- <a id="dr-1113"></a>**DR-1113** Each amount uses the format of a consumer UI, for example "-$12.00". ([the form of an amount](../../../web/packages/ui/design/content.md#ui-0157); [the sign of a negative amount](../../../web/packages/ui/design/content.md#ui-0158))
- <a id="dr-1114"></a>**DR-1114** The page of another member's account, or of an account that does not exist, is the web app's "not found" page. ([OWASP ASVS 5.0, 8.2.2][asvs-v8]; [RFC 9110, section 15.5.5][rfc9110-404])

## API

- <a id="dr-1115"></a>**DR-1115** The API identifies an account with an ID that the data recipient creates, not with the bank's account ID. ([Judgement: the data recipient's own account IDs](#dr-1152))
- <a id="dr-1116"></a>**DR-1116** The API returns a page of transactions for the parameters `page` and `page-size`. The page size is 25 by default and 100 at most. ([CDS: Pagination][cds-pagination]; [Judgement: the data holder's order and page size](#dr-1151))
- <a id="dr-1117"></a>**DR-1117** Each API response that contains collected data has `Cache-Control: no-store`. ([the cache headers of a web UI](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0008); [OWASP ASVS 5.0, 14.3.2][asvs-v14])

## Judgements

### <a id="dr-1150"></a>DR-1150 The collected data in the web app only

- Kind: choice
- Basis: Step 3.3. The CDS defines no data recipient page that shows CDR data. The use consent exists to show the data to the member ([the use of the data](consent.md#dr-0810)).
- Reason: A home page with each connection and its accounts is the view that a personal finance app shows. A page that shows only stored data makes no call to a bank, so it follows the collection's traffic rules.

### <a id="dr-1151"></a>DR-1151 The data holder's order and page size

- Kind: choice
- Basis: Step 3.3. Get Transactions For Account returns the transactions in order of effective time, newest first ([the data holder's order](../../dataholder/design/banking-apis.md#dh-1083)), and the CDS sets a default page size of 25 ([CDS: Pagination][cds-pagination]).
- Reason: The same order and page size as the bank let an engineer compare a web app page with a bank response.

### <a id="dr-1152"></a>DR-1152 The data recipient's own account IDs

- Kind: choice
- Basis: Step 3.2. A bank's account ID is CDR data, and the web app's paths appear in request spans ([route patterns in place of raw paths](../../../pkg/platform/telemetry/DESIGN.md#tele-0005)).
- Reason: An account ID that the data recipient creates is not an identifier that a bank issued, even in a path. The bank's account ID stays in the collected data tables only.

[asvs-v8]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x17-V8-Authorization.md
[asvs-v14]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x23-V14-Data-Protection.md
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-pagination]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#pagination
[cds-schema-account]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingaccountv3
[cds-schema-balance]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingbalance
[cds-schema-transaction]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingtransactionv2
[rfc9110-404]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.5
