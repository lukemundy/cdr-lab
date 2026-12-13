# Mock data holder: Banking APIs

This area covers the brand's customers and accounts, the APIs that return an arrangement's CDR data (Get Customer, accounts, balances, transactions and UserInfo) and the record of disclosures.

## Customers and accounts

The [operator interface](operator-interface.md) defines the fields of a request that creates customer data, and [consumer authentication](consumer-authentication.md) defines a customer's user identifiers.

- <a id="dh-1000"></a>**DH-1000** The data holder holds only the customer, account and transaction data that authentication, authorisation and the banking APIs need. For example, it holds no customer address or phone number. ([Judgement: only the required CDS fields and the named optional fields](operator-interface.md#dh-0771))
- <a id="dh-1001"></a>**DH-1001** A customer is a person. ([CDS: Get Customer][cds-get-customer]; [Judgement: only persons with their own accounts](#dh-1150))
- <a id="dh-1002"></a>**DH-1002** A customer has a customer number, a last name, an optional first name, an email address, a creation time and a last-change time. ([Judgement: only the required CDS fields and the named optional fields](operator-interface.md#dh-0771))
- <a id="dh-1003"></a>**DH-1003** The lab operator [creates a customer with the operator interface](operator-interface.md#dh-0720), or the consumer creates one by [signing up on the online bank site](online-bank-site-sign-in.md#dh-2002). Both follow the same rules. ([Judgement: only the required CDS fields and the named optional fields](operator-interface.md#dh-0771))
- <a id="dh-1004"></a>**DH-1004** An account has one customer, its only owner. ([CDS: BankingAccountV3][cds-schema-account]; [Judgement: only persons with their own accounts](#dh-1150))
- <a id="dh-1005"></a>**DH-1005** An account has these fields. ([CDS: Product Categories][cds-product-categories]; [CDS: BankingAccountV3][cds-schema-account]; [Judgement: only the required CDS fields and the named optional fields](operator-interface.md#dh-0771))
  - a display name
  - a `BankingProductCategoryV2` product category
  - a product name
  - a 6-digit BSB
  - a 6- to 10-digit account number
  - an optional credit limit
  - a creation time
  - a status, open or closed
  - a closing time, when closed
- <a id="dh-1006"></a>**DH-1006** An account is open when the lab operator creates it or when the consumer opens it on the online bank site. ([opening an account on the site](online-bank-site-accounts.md#dh-2210); [Judgement: only the close of an account changes the customer data](operator-interface.md#dh-0772))
- <a id="dh-1007"></a>**DH-1007** The lab operator, or the consumer on the online bank site, can close an open account. A closed account cannot be reopened. ([Judgement: only the close of an account changes the customer data](operator-interface.md#dh-0772); [Judgement: a closed account stays in its arrangements](#dh-1160))
- <a id="dh-1008"></a>**DH-1008** A customer is eligible while they have an open account. When the customer has no open account, [their arrangements end](end-of-an-arrangement.md#dh-0918). ([CDR Rules][cdr-rules], rule 1.10B(1)(b))
- <a id="dh-1009"></a>**DH-1009** Each account can be accessed online. ([CDR Rules][cdr-rules], Schedule 3, clause 2.1)
- <a id="dh-1010"></a>**DH-1010** The data holder creates an account identifier for each account, a random RFC 4122 UUID. It identifies the account only inside the data holder and is never sent to a data recipient. ([Judgement: a random account identifier with no meaning](#dh-1151))
- <a id="dh-1011"></a>**DH-1011** A transaction belongs to one account. It has the `BankingTransactionV2` fields that [the operator interface defines](operator-interface.md#dh-0748), and optionally the `extendedData` of `BankingTransactionDetailV3`. ([CDS: BankingTransactionDetailV3][cds-schema-transaction-detail]; [Judgement: only the required CDS fields and the named optional fields](operator-interface.md#dh-0771))
- <a id="dh-1012"></a>**DH-1012** A transaction does not change after the lab operator creates it. To show a posting, the lab operator creates a posted transaction and the pending transaction remains. ([CDS: BankingTransactionV2][cds-schema-transaction]; [Judgement: no link between a pending and a posted transaction](#dh-1152))
- <a id="dh-1013"></a>**DH-1013** An account's current balance is the sum of its posted transaction amounts. For example, posted amounts of `100.00` and `-30.00` give `70.00`. ([CDS: BankingBalance][cds-schema-balance]; [Judgement: balances from the transactions](#dh-1153))
- <a id="dh-1014"></a>**DH-1014** An account's available balance is its credit limit, plus the current balance, plus the negative amounts of its pending transactions. When this sum is less than zero, the available balance is zero. ([CDS: BankingBalance][cds-schema-balance]; [Judgement: balances from the transactions](#dh-1153))
- <a id="dh-1015"></a>**DH-1015** The consumer UI shows an account number only in masked form: `xxx-xxx` for the BSB, a space, and the account number with every digit except the last 4 replaced by the letter `x`. For example, `xxx-xxx xxxx5678`. ([CDS: Common Field Types][cds-common-field-types])
- <a id="dh-1016"></a>**DH-1016** All customer and account data is invented and does not copy any real person's data. ([Judgement: no personal information in the lab](#dh-1154))

## Access to the data

The rules in this group apply to the APIs on the resource base URI and to the UserInfo endpoint. Registration management defines the responses for [a software product that is not ACTIVE](registration-management.md#dh-0695).

- <a id="dh-1020"></a>**DH-1020** A request carries the access token in the `Authorization` header with the `Bearer` scheme. The data holder ignores an access token in the query or body. ([FAPI 1.0 Baseline, section 6.2.1][fapi-baseline-resource]; [RFC 6750, section 2.1][rfc6750-header])
- <a id="dh-1021"></a>**DH-1021** The data holder accepts an arrangement's access token only when all of these are true. ([FAPI 1.0 Baseline, section 6.2.1][fapi-baseline-resource]; [CDS: Holder of Key Mechanism][cds-hok]; [the token is valid only with its client certificate](../../../pkg/authserver/design/token-endpoint.md#auth-0055))
  - The token is not expired.
  - The token is not revoked.
  - The token's arrangement has not ended.
  - The token is bound to the request's client certificate.
- <a id="dh-1022"></a>**DH-1022** A client credentials token grants no access to an arrangement's CDR data. ([CDS: Authorisation Scopes][cds-authorisation-scopes])
- <a id="dh-1023"></a>**DH-1023** The data holder returns only the data of the arrangement's customer, only for the accounts in the arrangement, and only within the token's scopes. For example, a token with only `bank:accounts.basic:read` cannot retrieve transactions. ([FAPI 1.0 Baseline, section 6.2.1][fapi-baseline-resource])
- <a id="dh-1024"></a>**DH-1024** The data holder checks the access token before any other check on the request. For example, a request with a refused token and no `x-v` header gets 401. ([CDR Support: Error scenarios and responses][support-error-scenarios]; [the status check after the token check](registration-management.md#dh-0699))
- <a id="dh-1025"></a>**DH-1025** When the data holder refuses a token, the response is one of those in the table below, which follow RFC 6750. ([RFC 6750, section 3.1][rfc6750-errors])

| ID | Condition | Response | Source |
|---|---|---|---|
| <a id="dh-1026"></a>**DH-1026** | The request has no bearer token | 401 with `WWW-Authenticate: Bearer` | [RFC 6750, section 3.1][rfc6750-errors] |
| <a id="dh-1027"></a>**DH-1027** | The token is unknown, expired or revoked, belongs to an arrangement that ended, is not bound to the client certificate, or is a client credentials token | 401 with `WWW-Authenticate: Bearer error="invalid_token"` | [RFC 6750, section 3.1][rfc6750-errors]; [Judgement: invalid_token after the end of an arrangement](#dh-1156) |
| <a id="dh-1028"></a>**DH-1028** | On the resource base URI, the token lacks the API's scope | 403 with `WWW-Authenticate: Bearer error="insufficient_scope"` and the API's scope. The body contains the CDS error `urn:au-cds:error:cds-all:Authorisation/InvalidConsent`. | [RFC 6750, section 3.1][rfc6750-errors]; [CDS: HTTP Response Codes][cds-http-response-codes]; [CDS: Invalid Consent][cds-error-403-invalid-consent] |
| <a id="dh-1029"></a>**DH-1029** | On the UserInfo endpoint, the token lacks the scope `openid` | 403 with `WWW-Authenticate: Bearer error="insufficient_scope"` and the scope `openid`. The body contains the CDS error `urn:au-cds:error:cds-all:Authorisation/InvalidConsent`. | [RFC 6750, section 3.1][rfc6750-errors]; [CDS: HTTP Response Codes][cds-http-response-codes]; [CDS: Invalid Consent][cds-error-403-invalid-consent] |

- <a id="dh-1030"></a>**DH-1030** A 401 response for a refused token has no body. ([RFC 6750, section 3.1][rfc6750-errors]; [Judgement: no body for a 401 for a refused token](#dh-1155))
- <a id="dh-1031"></a>**DH-1031** Each successful response on the resource base URI uses [the response envelope](../../../pkg/cds/DESIGN.md#cdsl-0034), with [a `links.self`](../../../pkg/cds/DESIGN.md#cdsl-0035). ([CDS: Get Accounts][cds-get-accounts])
- <a id="dh-1032"></a>**DH-1032** A list on the resource base URI uses [the CDS pagination rules](../../../pkg/cds/DESIGN.md#cdsl-0017), for example Get Accounts. ([CDS: Get Accounts][cds-get-accounts])
- <a id="dh-1033"></a>**DH-1033** The data holder logs the `x-fapi-interaction-id` of each request on the resource base URI and on the UserInfo endpoint. ([FAPI 1.0 Baseline, section 6.2.1][fapi-baseline-resource]; [the values that telemetry must not contain](non-functional-requirements.md#dh-0008))

## Resource identifiers

- <a id="dh-1040"></a>**DH-1040** An `accountId` or a `transactionId` is a version 8 UUID built from a SHA-256 hash of three values: the software product ID, the customer number and the account's or transaction's identifier inside the data holder. ([RFC 9562, section 5.8][rfc9562-v8]; [CDS: ID Permanence][cds-id-permanence]; [Judgement: a hash with no key for the resource identifiers](#dh-1157))
- <a id="dh-1041"></a>**DH-1041** An `accountId` or `transactionId` carries no meaning and is not an operator interface identifier. ([CDS: ID Permanence][cds-id-permanence])
- <a id="dh-1042"></a>**DH-1042** A software product receives the same identifier for an account or transaction in every arrangement of the customer, even after it registers again. ([CDS: ID Permanence][cds-id-permanence]; [CDR Support: ID Permanence and PPID][support-ppid])
- <a id="dh-1043"></a>**DH-1043** A different software product or customer receives a different identifier for the same account or transaction. ([CDS: ID Permanence][cds-id-permanence]; [CDR Support: ID Permanence and PPID][support-ppid])

## Get Customer

- <a id="dh-1050"></a>**DH-1050** Get Customer returns the arrangement's customer with `customerUType` `person` and a `CommonPerson` object. ([CDS: Get Customer][cds-get-customer])
- <a id="dh-1051"></a>**DH-1051** The person has `lastName`, `firstName` when the customer has one, `middleNames` as an empty list, and `lastUpdateTime`, which is the time the customer last changed. ([CDS: CommonPerson][cds-schema-person]; [Judgement: no prefix, no suffix and no occupation for a person](#dh-1158))
- <a id="dh-1052"></a>**DH-1052** The person has no `prefix`, `suffix` or occupation. ([CDS: CommonPerson][cds-schema-person]; [Judgement: no prefix, no suffix and no occupation for a person](#dh-1158))

## Accounts

- <a id="dh-1060"></a>**DH-1060** Get Accounts returns the arrangement's accounts as `BankingAccountV3` records, in creation order. ([CDS: Get Accounts][cds-get-accounts])
- <a id="dh-1061"></a>**DH-1061** Get Accounts supports the filters `product-category`, `open-status` (default `ALL`) and `is-owned`. An account must match every filter in the request. For example, `open-status=CLOSED` returns only closed accounts. ([CDS: Get Accounts][cds-get-accounts])
- <a id="dh-1062"></a>**DH-1062** An account record has these fields: `accountId`, `displayName`, `maskedNumber`, `productCategory`, `productName`, `openStatus`, `isOwned` set to `true`, `accountOwnership` set to `ONE_PARTY`, and `creationDate`. ([CDS: BankingAccountV3][cds-schema-account]; [Judgement: a minimum set of optional fields for an account](#dh-1159))
- <a id="dh-1063"></a>**DH-1063** A closed account remains in the CDR data of any arrangement that includes it, with `openStatus` `CLOSED` and its transactions. ([CDR Rules][cdr-rules], Schedule 3, clause 3.2(7); [Judgement: a closed account stays in its arrangements](#dh-1160))
- <a id="dh-1064"></a>**DH-1064** Get Account Detail returns one of the arrangement's accounts as a `BankingAccountDetailV5` record. It adds `bsb` and `accountNumber`, digits only, and no other optional field. ([CDS: Get Account Detail][cds-get-account-detail]; [Judgement: a minimum set of optional fields for an account](#dh-1159))

## Balances

- <a id="dh-1070"></a>**DH-1070** Get Account Balance returns the balance of one of the arrangement's accounts. ([CDS: Get Account Balance][cds-get-account-balance])
- <a id="dh-1071"></a>**DH-1071** Get Bulk Balances returns the balances of the arrangement's accounts, with [the Get Accounts filters](#dh-1061). ([CDS: Get Bulk Balances][cds-get-bulk-balances])
- <a id="dh-1072"></a>**DH-1072** Get Balances For Specific Accounts returns the balances for the accounts in `data.accountIds`. ([CDS: Get Balances For Specific Accounts][cds-get-balances-specific])
- <a id="dh-1073"></a>**DH-1073** A balance has `accountId`, `currentBalance`, `availableBalance` and `creditLimit`, derived from [the account's balances](#dh-1013). It has no `amortisedLimit`, `currency` or `purses`, so the currency is the default `AUD`. ([CDS: BankingBalance][cds-schema-balance])
- <a id="dh-1074"></a>**DH-1074** Get Balances For Specific Accounts returns one balance for each distinct `accountId` in `data.accountIds`, in Get Accounts order, with pagination. For example, an `accountId` listed twice produces one balance. ([CDS: Get Balances For Specific Accounts][cds-get-balances-specific]; [Judgement: one balance for each different accountId, in the sequence of Get Accounts](#dh-1161))
- <a id="dh-1075"></a>**DH-1075** When `data.accountIds` is empty, Get Balances For Specific Accounts returns an empty list. ([CDS: Get Balances For Specific Accounts][cds-get-balances-specific]; [Judgement: one balance for each different accountId, in the sequence of Get Accounts](#dh-1161))

## Transactions

- <a id="dh-1080"></a>**DH-1080** Get Transactions For Account returns the transactions of one of the arrangement's accounts as `BankingTransactionV2` records. ([CDS: Get Transactions For Account][cds-get-transactions])
- <a id="dh-1081"></a>**DH-1081** The Get Transactions For Account response sets [`meta.isQueryParamUnsupported` to `false`](../../../pkg/cds/DESIGN.md#cdsl-0032). ([CDS: Get Transactions For Account][cds-get-transactions])
- <a id="dh-1082"></a>**DH-1082** A transaction's effective time is its `postingDateTime` when it has one, and its `executionDateTime` otherwise. ([CDS: Get Transactions For Account][cds-get-transactions]; [Judgement: a required execution time for a pending transaction](#dh-1162))
- <a id="dh-1083"></a>**DH-1083** The list is in descending order of effective time. Transactions with the same effective time are in descending order of creation. ([CDS: Get Transactions For Account][cds-get-transactions]; [Judgement: the creation as the second order of the transactions](#dh-1163))
- <a id="dh-1084"></a>**DH-1084** The filters are `oldest-time`, `newest-time`, `min-amount`, `max-amount` and `text`. A transaction must match every filter in the request. ([CDS: Get Transactions For Account][cds-get-transactions])
- <a id="dh-1085"></a>**DH-1085** When `newest-time` is absent, it is the request time, and when `oldest-time` is absent, it is `newest-time` minus 90 days. ([CDS: Get Transactions For Account][cds-get-transactions]; [Judgement: the time of the request as the default newest-time](#dh-1164))
- <a id="dh-1086"></a>**DH-1086** The time filters include their limits and apply to the effective time. ([CDS: Get Transactions For Account][cds-get-transactions])
- <a id="dh-1087"></a>**DH-1087** The `text` filter returns the transactions whose `description` or `reference` contains the value, ignoring case. For example, `text=coffee` returns a transaction with the description "Corner Coffee". ([CDS: Get Transactions For Account][cds-get-transactions]; [Judgement: support for the text filter](#dh-1165))
- <a id="dh-1088"></a>**DH-1088** The data holder returns only transactions whose effective time is no more than 2 years before the request time. ([CDR Rules][cdr-rules], Schedule 3, clause 3.2(6)(a); [Judgement: transactions of 2 years at most](#dh-1166))
- <a id="dh-1089"></a>**DH-1089** An `oldest-time` more than 2 years before the request time is not an error. ([CDR Support: Error scenarios and responses][support-error-scenarios]; [Judgement: transactions of 2 years at most](#dh-1166))
- <a id="dh-1090"></a>**DH-1090** A transaction has `isDetailAvailable` set to `true` only when it has `extendedData`. ([CDS: BankingTransactionV2][cds-schema-transaction]; [Judgement: detail only for a transaction with extended data](#dh-1167))
- <a id="dh-1091"></a>**DH-1091** Get Transaction Detail returns one of the account's transactions as a `BankingTransactionDetailV3` record, with its `extendedData`. [The 2-year limit](#dh-1088) applies. ([CDS: Get Transaction Detail][cds-get-transaction-detail]; [the error for a transaction without detail](api-standards.md#dh-0448))

## UserInfo

- <a id="dh-1100"></a>**DH-1100** The UserInfo endpoint accepts `GET` and `POST`. ([CDS: UserInfo endpoint][cds-userinfo-endpoint]; [OpenID Connect Core, section 5.3][oidc-core-userinfo]; [Judgement: a UserInfo endpoint with plain JSON](#dh-1168))
- <a id="dh-1101"></a>**DH-1101** The UserInfo response contains `sub`, which equals the `sub` of the arrangement's ID token. ([OpenID Connect Core, section 5.3][oidc-core-userinfo]; [CDS: Scopes and Claims][cds-scopes-and-claims])
- <a id="dh-1102"></a>**DH-1102** For a token with the scope `profile`, the UserInfo response also contains `name`, `family_name` and `updated_at`, and `given_name` when the customer has a first name. ([CDS: Scopes and Claims][cds-scopes-and-claims])
- <a id="dh-1103"></a>**DH-1103** The UserInfo response contains no `auth_time`. ([CDS: Scopes and Claims][cds-scopes-and-claims])
- <a id="dh-1104"></a>**DH-1104** The UserInfo response is plain JSON, neither signed nor encrypted. ([OpenID Connect Core, section 5.3.2][oidc-core-userinfo-response]; [Judgement: a UserInfo endpoint with plain JSON](#dh-1168))
- <a id="dh-1105"></a>**DH-1105** The UserInfo endpoint requires a token with the scope `openid`. ([OpenID Connect Core, section 5.3][oidc-core-userinfo])

## Record of disclosures

- <a id="dh-1110"></a>**DH-1110** The data holder records each disclosure of CDR data. A disclosure is a 2xx response from an API on the resource base URI or from the UserInfo endpoint, for an arrangement's access token. ([CDR Rules][cdr-rules], rule 7.9(1) and rule 9.3(1)(d); [Judgement: one record for each response](#dh-1170))
- <a id="dh-1111"></a>**DH-1111** A record holds the `cdr_arrangement_id`, the data cluster and the response time. ([CDR Rules][cdr-rules], rule 9.3(1)(d); [Judgement: one record for each response](#dh-1170))
- <a id="dh-1112"></a>**DH-1112** The record identifies the data cluster by the API's scope, using the data cluster for that scope in [the authorisation page's scope table](authorisation.md#dh-0805). ([CDR Support: Data Holder Dashboard data sharing display at data cluster level][support-dashboard-clusters]; [Judgement: the scope of the API as the data cluster](#dh-1171))
- <a id="dh-1113"></a>**DH-1113** For an API with the scope `bank:accounts.detail:read`, the data cluster depends on the arrangement's scopes, as on the authorisation page. For example, with `bank:accounts.basic:read` it is [Account numbers and features](authorisation.md#dh-0807). ([CDR Support: Data Holder Dashboard data sharing display at data cluster level][support-dashboard-clusters]; [Judgement: the scope of the API as the data cluster](#dh-1171))
- <a id="dh-1114"></a>**DH-1114** For the UserInfo endpoint, the data cluster is [the `profile` data cluster](authorisation.md#dh-0810). ([CDR Support: Data Holder Dashboard data sharing display at data cluster level][support-dashboard-clusters])
- <a id="dh-1115"></a>**DH-1115** A UserInfo response for a token without the `profile` scope creates no record. ([CDS: Data Language Standards][cds-data-language]; [Judgement: no record for a UserInfo response with no profile scope](#dh-1174))
- <a id="dh-1116"></a>**DH-1116** A 2xx response with no records is still a disclosure, for example a response with no transactions in the period. ([CDR Rules][cdr-rules], rule 9.3(1)(d); [Judgement: a response with no records is a disclosure](#dh-1173))
- <a id="dh-1117"></a>**DH-1117** The data holder writes the record before it sends any byte of the response. ([CDR Rules][cdr-rules], rule 9.3(1)(d); [Judgement: the record before the response](#dh-1172))
- <a id="dh-1118"></a>**DH-1118** When the data holder cannot write the record, the response is 500 without CDR data. ([CDR Rules][cdr-rules], rule 9.3(1)(d); [Judgement: the record before the response](#dh-1172))
- <a id="dh-1119"></a>**DH-1119** A response that is not 2xx creates no record. ([CDR Rules][cdr-rules], rule 9.3(1)(d))
- <a id="dh-1120"></a>**DH-1120** A response to `HEAD` creates no record, because it has no body. ([RFC 9110, section 9.3.2][rfc9110-head])
- <a id="dh-1121"></a>**DH-1121** The [consumer dashboard](consumer-dashboard.md#dh-1919) shows a disclosure at the first read after the response. ([CDR Rules][cdr-rules], rule 7.9(1))
- <a id="dh-1122"></a>**DH-1122** The data holder never removes a disclosure record. ([CDR Rules][cdr-rules], rule 9.3(5); [Judgement: no removal of the records of disclosures](#dh-1175))

## Judgements

### <a id="dh-1150"></a>DH-1150 Only persons with their own accounts

- Kind: choice
- Basis: Step 3.3. The CDS also covers organisations, joint accounts, secondary users and nominated representatives ([CDS: Authorisation Standards][cds-authorisation-standards]).
- Reason: One consumer with their own accounts is enough to prove the authorisation flow. The other kinds add rules for profiles, approvals and notices without changing the protocol.

### <a id="dh-1151"></a>DH-1151 A random account identifier with no meaning

- Kind: choice
- Basis: Step 3.3. No source defines an account's identifier inside a data holder.
- Reason: The authorisation page and the arrangement need a value for each account, and a meaningless identifier keeps the account number out of forms and arrangements. It is not the banking APIs' `accountId`, which follows [the resource identifier rules](#dh-1040). The operator interface exposes it so that a lab user can find an arrangement's accounts.

### <a id="dh-1152"></a>DH-1152 No link between a pending and a posted transaction

- Kind: choice
- Basis: Step 3.3. The CDS does not require a link between a pending transaction and its posted transaction ([CDS: BankingTransactionV2][cds-schema-transaction]).
- Reason: It is the simplest model.

### <a id="dh-1153"></a>DH-1153 Balances from the transactions

- Kind: choice
- Basis: Step 3.3. The CDS sets no rule for calculating a balance. It says that the balance matches the balance in the data holder's other channels ([CDS: Data Latency][cds-data-latency]).
- Reason: Balances that agree with the transactions let a data recipient test both, and the lab operator does not have to keep two values consistent.

### <a id="dh-1154"></a>DH-1154 No personal information in the lab

- Kind: choice
- Basis: Step 3.1. The CDR protects the data of real consumers, and the lab has no real consumers.
- Reason: The lab must hold no personal information, and invented data carries no privacy risk.

### <a id="dh-1155"></a>DH-1155 No body for a 401 for a refused token

- Kind: choice
- Basis: Step 3.2. RFC 6750 defines the `WWW-Authenticate` values and no body ([RFC 6750, section 3.1][rfc6750-errors]). The CDS defines no error code for a 401 ([CDS: HTTP Response Codes][cds-http-response-codes]).
- Reason: The header gives the client all the information, and registration management returns the same 401 responses.

### <a id="dh-1156"></a>DH-1156 invalid_token after the end of an arrangement

- Kind: conflict
- Basis: Step 1. The CDS lists 403 `Authorisation/RevokedConsent` for an ended arrangement, as a SHOULD ([CDS: Consent Is Revoked][cds-error-403-revoked-consent]). The CDS also requires that ending an arrangement revokes its tokens ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]), and FAPI requires the RFC 6750 errors, which give 401 `invalid_token` for a revoked token ([FAPI 1.0 Baseline, section 6.2.1][fapi-baseline-resource]; [CDR Support: Error scenarios and responses][support-error-scenarios]).
- Reason: The token of an ended arrangement is a revoked token, so the MUST rules apply.

### <a id="dh-1157"></a>DH-1157 A hash with no key for the resource identifiers

- Kind: choice
- Basis: Step 3.3. The CDS forbids an identifier that carries meaning or is shared between two software products, and it names a hash for a `transactionId` ([CDS: ID Permanence][cds-id-permanence]; [CDS: BankingTransactionV2][cds-schema-transaction]). The ACCC suggests an identifier for each subject, or for each pair of subject and client ([CDR Support: ID Permanence and PPID][support-ppid]).
- Reason: A hash needs no stored value for each pair of resource and software product, and one method for accounts and transactions is one rule to keep correct. The internal identifiers are random UUIDs that no data recipient receives, so no party can predict or reverse the hash and a key adds nothing. A new registration keeps the software product ID, so the identifiers stay the same.

### <a id="dh-1158"></a>DH-1158 No prefix, no suffix and no occupation for a person

- Kind: choice
- Basis: Step 3.3. Only `lastName` and `middleNames` are required, and occupation is optional ([CDS: CommonPerson][cds-schema-person]).
- Reason: The lab needs no further personal data.

### <a id="dh-1159"></a>DH-1159 A minimum set of optional fields for an account

- Kind: choice
- Basis: Step 3.3. The CDS marks the other account and account detail fields as optional ([CDS: BankingAccountV3][cds-schema-account]; [CDS: Get Account Detail][cds-get-account-detail]).
- Reason: The account holds no other data, and a product's rates, fees and features are in the product reference data.

### <a id="dh-1160"></a>DH-1160 A closed account stays in its arrangements

- Kind: choice
- Basis: Step 3.3. A closed account's data is voluntary consumer data ([CDR Rules][cdr-rules], Schedule 3, clause 3.2(7); [CDR Support: Closed accounts in the banking and non-bank lenders sectors][support-closed-accounts]).
- Reason: A data recipient can then test `openStatus` and its filter. A consumer selects an account so that its data is shared, and the arrangements end when the customer has no open account.

### <a id="dh-1161"></a>DH-1161 One balance for each different accountId, in the sequence of Get Accounts

- Kind: choice
- Basis: Step 3.3. The schema permits an empty `accountIds` and sets no rule for duplicates or ordering ([CDS: Get Balances For Specific Accounts][cds-get-balances-specific]).
- Reason: One record for each account keeps `totalRecords` correct, and one order for the three balance APIs gives stable pages.

### <a id="dh-1162"></a>DH-1162 A required execution time for a pending transaction

- Kind: choice
- Basis: Step 3.3. The CDS uses the posting time, then the execution time, then a time that the data holder chooses ([CDS: Get Transactions For Account][cds-get-transactions]).
- Reason: The lab operator must supply a pending transaction's `executionDateTime`, so the third case does not occur.

### <a id="dh-1163"></a>DH-1163 The creation as the second order of the transactions

- Kind: choice
- Basis: Step 3.3. The CDS defines only ordering by effective time ([CDS: Get Transactions For Account][cds-get-transactions]).
- Reason: Pagination needs a stable order.

### <a id="dh-1164"></a>DH-1164 The time of the request as the default newest-time

- Kind: choice
- Basis: Step 3.3. The CDS gives "today" as the default and does not give a time ([CDS: Get Transactions For Account][cds-get-transactions]).
- Reason: The request time includes every transaction up to that moment and needs no time zone.

### <a id="dh-1165"></a>DH-1165 Support for the text filter

- Kind: choice
- Basis: Step 3.3. The CDS makes the `text` filter optional for a data holder ([CDS: Get Transactions For Account][cds-get-transactions]).
- Reason: A substring match is simple, and lets a data recipient test the filter.

### <a id="dh-1166"></a>DH-1166 Transactions of 2 years at most

- Kind: choice
- Basis: Step 3.3. Older transactions are not required consumer data ([CDR Rules][cdr-rules], Schedule 3, clause 3.2(6)(a)). The ACCC permits an error for an older `oldest-time` but does not require one ([CDR Support: Error scenarios and responses][support-error-scenarios]).
- Reason: The data holder shares only required data, and refusing an older `oldest-time` brings a data recipient no benefit.

### <a id="dh-1167"></a>DH-1167 Detail only for a transaction with extended data

- Kind: choice
- Basis: Step 3.3. The detail object is required, and a request for a transaction without detail gets 404 ([CDR Support: Error scenarios and responses][support-error-scenarios]).
- Reason: The lab operator can then create every case that a data recipient must handle.

### <a id="dh-1168"></a>DH-1168 A UserInfo endpoint with plain JSON

- Kind: conflict
- Basis: Step 1. The CDS says that data holders MUST support a UserInfo endpoint ([CDS: UserInfo endpoint][cds-userinfo-endpoint]). Its list of configuration fields says `userinfo_endpoint` is necessary only for the hybrid flow ([CDS: OpenID Provider Configuration endpoint][cds-oidc-config]).
- Reason: The first rule is a direct requirement, and the hybrid flow is retired. OpenID Connect permits plain JSON when the registration does not request a signed response ([OpenID Connect Core, section 5.3.2][oidc-core-userinfo-response]).

### <a id="dh-1170"></a>DH-1170 One record for each response

- Kind: choice
- Basis: Step 3.3. The dashboard must show what CDR data was disclosed and when, and the data holder must keep records of disclosures ([CDR Rules][cdr-rules], rule 1.15(3)(f), rule 7.9(1) and rule 9.3(1)(d)). The ACCC says that the dashboard shows the first and last date for each data cluster ([CDR Support: Privacy Safeguard 5 - dates on the consumer dashboards][support-dashboard-dates]; [CDR Support: Data Holder Dashboard data sharing display at data cluster level][support-dashboard-clusters]).
- Reason: One record for each response meets all three rules, and the dashboard derives the first and last date from the records. A disclosure does not change an arrangement's state, so it is a record and not an event, like a transaction ([ADR 0003][adr-0003]).

### <a id="dh-1171"></a>DH-1171 The scope of the API as the data cluster

- Kind: choice
- Basis: Step 3.3. The ACCC says that the dashboard shows the sharing for each data cluster ([CDR Support: Data Holder Dashboard data sharing display at data cluster level][support-dashboard-clusters]), and defines no form for the record.
- Reason: The scope is stable and selects one data cluster for an arrangement, while a data cluster's language can change with the CDS.

### <a id="dh-1172"></a>DH-1172 The record before the response

- Kind: choice
- Basis: Step 3.3. Rule 9.3(1)(d) requires a record of each disclosure ([CDR Rules][cdr-rules]), and no source says when to write the record.
- Reason: A response that has already left could lack its record. A response is at most one CDS page, so holding it in memory costs little.

### <a id="dh-1173"></a>DH-1173 A response with no records is a disclosure

- Kind: choice
- Basis: Step 3.3. Rule 9.3(1)(d) does not say whether an empty response is a disclosure ([CDR Rules][cdr-rules]).
- Reason: The data recipient learns that the data holder has no data in that data cluster for the period, and the data holder cannot know which responses the data recipient uses.

### <a id="dh-1174"></a>DH-1174 No record for a UserInfo response with no profile scope

- Kind: choice
- Basis: Step 3.3. The `sub` belongs to no CDS data cluster ([CDS: Data Language Standards][cds-data-language]).
- Reason: The dashboard has no data cluster to show for that response.

### <a id="dh-1175"></a>DH-1175 No removal of the records of disclosures

- Kind: choice
- Basis: Step 3.3. Rule 9.3(5) requires the data holder to keep the records for 6 years ([CDR Rules][cdr-rules]).
- Reason: Keeping a record longer meets the rule, and the data holder's other records are kept as well. A production service can operate this way, so it is not a production gap.

[adr-0003]: ../../../docs/adr/0003-event-sourcing.md
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-arrangement-revocation]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-arrangement-revocation-endpoint
[cds-authorisation-scopes]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#authorisation-scopes
[cds-authorisation-standards]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#authorisation-standards
[cds-common-field-types]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#common-field-types
[cds-data-language]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-language-standards-common
[cds-data-latency]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-latency
[cds-error-403-invalid-consent]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-403-authorisation-invalid-consent
[cds-error-403-revoked-consent]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#error-403-authorisation-revoked-consent
[cds-get-account-balance]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-account-balance
[cds-get-account-detail]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-account-detail
[cds-get-accounts]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-accounts
[cds-get-balances-specific]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-balances-for-specific-accounts
[cds-get-bulk-balances]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-bulk-balances
[cds-get-customer]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-common-api_get-customer
[cds-get-transaction-detail]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-transaction-detail
[cds-get-transactions]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_get-transactions-for-account
[cds-hok]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#holder-of-key-mechanism
[cds-http-response-codes]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#http-response-codes
[cds-id-permanence]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#id-permanence
[cds-oidc-config]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#openid-provider-configuration-endpoint
[cds-product-categories]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#product-categories
[cds-schema-account]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingaccountv3
[cds-schema-balance]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingbalance
[cds-schema-person]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-common-api_schemas_tocScommonperson
[cds-schema-transaction]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingtransactionv2
[cds-schema-transaction-detail]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingtransactiondetailv3
[cds-scopes-and-claims]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#scopes-and-claims
[cds-userinfo-endpoint]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#userinfo-endpoint
[fapi-baseline-resource]: https://openid.net/specs/openid-financial-api-part-1-1_0.html#protected-resources-provisions
[oidc-core-userinfo]: https://openid.net/specs/openid-connect-core-1_0.html#UserInfo
[oidc-core-userinfo-response]: https://openid.net/specs/openid-connect-core-1_0.html#UserInfoResponse
[rfc6750-errors]: https://www.rfc-editor.org/rfc/rfc6750#section-3.1
[rfc6750-header]: https://www.rfc-editor.org/rfc/rfc6750#section-2.1
[rfc9110-head]: https://www.rfc-editor.org/rfc/rfc9110#section-9.3.2
[rfc9562-v8]: https://www.rfc-editor.org/rfc/rfc9562#section-5.8
[support-closed-accounts]: https://cdr-support.zendesk.com/hc/en-us/articles/14519397304079
[support-dashboard-clusters]: https://cdr-support.zendesk.com/hc/en-us/articles/4920717853327
[support-dashboard-dates]: https://cdr-support.zendesk.com/hc/en-us/articles/5333587630095
[support-error-scenarios]: https://cdr-support.zendesk.com/hc/en-us/articles/5729181240591
[support-ppid]: https://cdr-support.zendesk.com/hc/en-us/articles/5505351487631
