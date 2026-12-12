# Mock data holder: Operator interface

This area specifies the lab-only operator interface, which creates customers, accounts and transactions, loads sets of customers, closes accounts and withdraws authorisations. A production data holder takes its customers, accounts and transactions from its banking systems. In the lab, the operator interface creates them, and a real component does not depend on it.

## Operations

| ID | Action | Method and path | Request body | Success | Source |
|---|---|---|---|---|---|
| <a id="dh-0720"></a>**DH-0720** | Create a customer | `POST /v1/customers` | `lastName`, `emailAddress`, and optionally `firstName` | 201 with the customer, including its `customerNumber` | [Judgement: an operator interface for the customer data of the lab](#dh-0770) |
| <a id="dh-0721"></a>**DH-0721** | Read a customer | `GET /v1/customers/{customerNumber}` | None | 200 with the customer and its `accounts`, in creation order | [Judgement: an operator interface for the customer data of the lab](#dh-0770) |
| <a id="dh-0722"></a>**DH-0722** | Create an account | `POST /v1/customers/{customerNumber}/accounts` | `displayName`, `productCategory`, `productName`, `bsb`, `accountNumber`, and optionally `creditLimit` | 201 with the account, including its `accountId` | [Judgement: an operator interface for the customer data of the lab](#dh-0770) |
| <a id="dh-0723"></a>**DH-0723** | Close an account | `POST /v1/customers/{customerNumber}/accounts/{accountId}/close` | None | 200 with the account | [Judgement: an operator interface for the customer data of the lab](#dh-0770) |
| <a id="dh-0724"></a>**DH-0724** | Create a transaction | `POST /v1/customers/{customerNumber}/accounts/{accountId}/transactions` | `type`, `status`, `description`, `amount`, and optionally `reference`, `postingDateTime`, `executionDateTime`, `valueDateTime`, `merchantName`, `merchantCategoryCode`, `billerCode`, `billerName`, `crn`, `apcaNumber` and `extendedData` | 201 with the transaction, including its `transactionId` | [Judgement: an operator interface for the customer data of the lab](#dh-0770) |
| <a id="dh-0725"></a>**DH-0725** | Read an account's transactions | `GET /v1/customers/{customerNumber}/accounts/{accountId}/transactions` | None | 200 with the transactions, in creation order | [Judgement: an operator interface for the customer data of the lab](#dh-0770) |
| <a id="dh-0726"></a>**DH-0726** | Read a customer's arrangements | `GET /v1/customers/{customerNumber}/arrangements` | None | 200 with the arrangements, in creation order | [CDR Rules][cdr-rules], rule 9.3; [Judgement: an operator interface for the customer data of the lab](#dh-0770) |
| <a id="dh-0727"></a>**DH-0727** | Withdraw an authorisation | `POST /v1/customers/{customerNumber}/arrangements/{arrangementId}/withdraw` | None | 200 with the arrangement | [CDR Rules][cdr-rules], rule 4.25(1)(b); [CDS: Withdrawal Standards][cds-withdrawal-standards] |
| <a id="dh-2649"></a>**DH-2649** | Load customers | `POST /v1/customer-loads` | a [customer load file](#dh-2650) | 200 with [the result for each customer](#dh-2662) | [Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040] |

## Listener and access

The operator interface follows the [operator interface library](../../../pkg/platform/operatorhttp/DESIGN.md): [each request carries the operator token](../../../pkg/platform/operatorhttp/DESIGN.md#opi-0001), [the operator token comes from the configuration](../../../pkg/platform/operatorhttp/DESIGN.md#opi-0004), [the `Host` allowlist has no default](../../../pkg/platform/operatorhttp/DESIGN.md#opi-0005) and [browsers permit no cross-origin requests](../../../pkg/platform/operatorhttp/DESIGN.md#opi-0007).

- <a id="dh-0728"></a>**DH-0728** The operator interface is on [the internal listener](deployment.md#dh-2623), which is separate from the CDR APIs. ([Judgement: an operator interface for the customer data of the lab](#dh-0770); [Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="dh-2628"></a>**DH-2628** The operator interface serves every path under `/v1/`, so `GET /v1/unknown` with no token gets [401](../../../pkg/platform/operatorhttp/DESIGN.md#opi-0001). ([Judgement: an operator interface for the customer data of the lab](#dh-0770))

## Bodies and errors

- <a id="dh-0729"></a>**DH-0729** Request and response bodies are JSON. ([Judgement: an operator interface for the customer data of the lab](#dh-0770))
- <a id="dh-0730"></a>**DH-0730** When a request body is invalid, the response is 400 and the `detail` names each failing field and rule. A body with [a field that the table does not list](../../../pkg/platform/jsonhttp/DESIGN.md#body-0001) is invalid, for example. ([RFC 9457, section 3.1.4][rfc9457-detail])
- <a id="dh-2615"></a>**DH-2615** When a request body exceeds its limit, the response is 413. The limit is 1 MiB for a customer load and 64 KiB for every other body. ([the status of a body over its limit](../../../pkg/platform/problem/DESIGN.md#prob-0012); [Judgement: a body limit for each operation, with 413](operator-console-api.md#dh-1681); [Judgement: a body limit of 1 MiB for a customer load](#dh-2667))
- <a id="dh-0731"></a>**DH-0731** An error response's `detail` does not repeat any value from the request. ([RFC 9457, section 3.1.4][rfc9457-detail])
- <a id="dh-0732"></a>**DH-0732** A request for a customer that does not exist gets 404. ([RFC 9110, section 15.5.5][rfc9110-404])
- <a id="dh-0733"></a>**DH-0733** An error response is a [problem details](../../../docs/spec/glossary.md#problem-details) body with [the type `about:blank`](../../../pkg/platform/problem/DESIGN.md#prob-0001). ([RFC 9457][rfc9457])

## Customers and accounts

- <a id="dh-0734"></a>**DH-0734** A `lastName` has 1 to 100 characters, and a `firstName` has at most 100. ([Judgement: only the required CDS fields and the named optional fields](#dh-0771))
- <a id="dh-0735"></a>**DH-0735** An `emailAddress` is one RFC 5321 address. ([RFC 5321, section 4.1.2][rfc5321-mailbox])
- <a id="dh-0736"></a>**DH-0736** When another customer of the brand has the `emailAddress`, ignoring case, the response is 409, and the `detail` omits the address. ([RFC 9110, section 15.5.10][rfc9110-409]; [the uniqueness of the email address](consumer-authentication.md#dh-1202))
- <a id="dh-0737"></a>**DH-0737** A `displayName` and a `productName` have 1 to 100 characters. ([Judgement: only the required CDS fields and the named optional fields](#dh-0771))
- <a id="dh-0738"></a>**DH-0738** A `productCategory` is a value of `BankingProductCategoryV2`. ([CDS: Product Categories][cds-product-categories])
- <a id="dh-0739"></a>**DH-0739** A `bsb` has 6 digits, and an `accountNumber` has 6 to 10. ([Judgement: only the required CDS fields and the named optional fields](#dh-0771))
- <a id="dh-0740"></a>**DH-0740** The `bsb` and `accountNumber` pair is unique in the brand, and a second account with the same pair gets 409. ([RFC 9110, section 15.5.10][rfc9110-409])
- <a id="dh-0741"></a>**DH-0741** A `creditLimit` is an AmountString with exactly 2 decimal digits, and it is zero or more, for example `500.00`. ([CDS: Common Field Types][cds-common-field-types]; [Judgement: two decimal digits in an amount from the lab operator](#dh-0773))
- <a id="dh-0742"></a>**DH-0742** When the `creditLimit` is absent, it is `0.00`. ([Judgement: only the required CDS fields and the named optional fields](#dh-0771))
- <a id="dh-0743"></a>**DH-0743** The operator interface returns the full account number, unmasked. ([CDS: Common Field Types][cds-common-field-types]; [Judgement: no mask of the account number for the lab operator](#dh-0774))
- <a id="dh-0744"></a>**DH-0744** The lab operator cannot remove a customer, an account or a transaction. ([Judgement: only the close of an account changes the customer data](#dh-0772))
- <a id="dh-0745"></a>**DH-0745** The lab operator cannot change a customer or a transaction. The only change to an account is its close. ([Judgement: only the close of an account changes the customer data](#dh-0772))
- <a id="dh-0746"></a>**DH-0746** A request for another customer's account gets 404. ([RFC 9110, section 15.5.5][rfc9110-404])
- <a id="dh-0747"></a>**DH-0747** Closing an account that is already closed gets 409. ([RFC 9110, section 15.5.10][rfc9110-409])

## Transactions

- <a id="dh-0748"></a>**DH-0748** Transaction fields have the names, types and enumerations of `BankingTransactionV2` and `BankingTransactionDetailV3`. ([CDS: BankingTransactionDetailV3][cds-schema-transaction-detail]; [Judgement: only the required CDS fields and the named optional fields](#dh-0771))
- <a id="dh-0749"></a>**DH-0749** An `amount` is an AmountString with exactly 2 decimal digits, for example `-12.50`. ([CDS: Common Field Types][cds-common-field-types]; [Judgement: two decimal digits in an amount from the lab operator](#dh-0773))
- <a id="dh-0750"></a>**DH-0750** A `description` has 1 to 500 characters. ([Judgement: only the required CDS fields and the named optional fields](#dh-0771))
- <a id="dh-0751"></a>**DH-0751** When the `reference` is absent, it is an empty string. ([CDS: BankingTransactionDetailV3][cds-schema-transaction-detail])
- <a id="dh-0752"></a>**DH-0752** A `POSTED` transaction has a `postingDateTime`. ([CDS: BankingTransactionDetailV3][cds-schema-transaction-detail])
- <a id="dh-0753"></a>**DH-0753** A `PENDING` transaction has an `executionDateTime`. ([CDS: BankingTransactionDetailV3][cds-schema-transaction-detail])
- <a id="dh-0754"></a>**DH-0754** `extendedData` has these fields. ([CDS: BankingTransactionDetailV3][cds-schema-transaction-detail]; [Judgement: only the NPP extension in the extended data](#dh-2620))
  - `payer`, for a positive amount
  - `payee`, for a negative amount
  - `extensionUType`, with the value `nppPayload`
  - `nppPayload.service`, a value of `NppPaymentService`
  - `nppPayload.serviceVersion`, with 2 digits, for example `03`
  - `nppPayload.extendedDescription`, with at least 1 character
- <a id="dh-0755"></a>**DH-0755** A request for a transaction in another customer's account gets 404. ([RFC 9110, section 15.5.5][rfc9110-404])
- <a id="dh-0756"></a>**DH-0756** Creating a transaction for a closed account gets 409. ([RFC 9110, section 15.5.10][rfc9110-409])
- <a id="dh-0757"></a>**DH-0757** The operator interface's `transactionId` is not the banking APIs' `transactionId`. ([the resource identifiers of the banking APIs](banking-apis.md#dh-1041))

## Arrangements

- <a id="dh-0758"></a>**DH-0758** An arrangement has these fields. ([CDS: CDR Arrangement ID][cds-arrangement-id]; [CDR Rules][cdr-rules], rule 9.3)
  - `arrangementId`: its `cdr_arrangement_id`
  - `softwareId`
  - `clientName`
  - `scopes`
  - `accountIds`: the operator interface's account identifiers
  - `confirmedAt` and `sharingEndsAt`
- <a id="dh-0759"></a>**DH-0759** An arrangement's `clientName` is the registration's `client_name` at the confirmation, and a later change to the registration does not alter it. ([CDR Rules][cdr-rules], rule 9.3; [Judgement: the client name of an arrangement at the confirmation](#dh-0775))
- <a id="dh-0760"></a>**DH-0760** An arrangement that ended before `sharingEndsAt` also has `endedAt` and `endReason`, where `endReason` names the event that ended it. ([the end of an arrangement](end-of-an-arrangement.md#dh-0900))
  - `REVOKED_BY_DATA_RECIPIENT`: the software product [revoked the arrangement](end-of-an-arrangement.md#dh-0902) or [deleted its registration](end-of-an-arrangement.md#dh-2618)
  - `WITHDRAWN_BY_CONSUMER`: the consumer or the operator [withdrew the authorisation](end-of-an-arrangement.md#dh-0903)
  - `CONSUMER_NOT_ELIGIBLE`: the customer has [no open account](end-of-an-arrangement.md#dh-0904)
  - `SOFTWARE_PRODUCT_REMOVED`: the software product [became REMOVED](end-of-an-arrangement.md#dh-0905) on the Register
- <a id="dh-0761"></a>**DH-0761** An arrangement with the end reason `WITHDRAWN_BY_CONSUMER` also has `withdrawalMethod`, either `CONSUMER_DASHBOARD` or `ALTERNATIVE_METHOD`. ([CDR Rules][cdr-rules], rule 4.25(1))
- <a id="dh-0762"></a>**DH-0762** An arrangement with a notice also has `noticeStatus`, one of `PENDING`, `COMPLETE` or `FAILED`. ([the notice to the data recipient](end-of-an-arrangement.md#dh-0924))
- <a id="dh-0763"></a>**DH-0763** A request for another customer's arrangement gets 404. ([RFC 9110, section 15.5.5][rfc9110-404])
- <a id="dh-0764"></a>**DH-0764** Withdrawing an arrangement that has ended gets 409. ([RFC 9110, section 15.5.10][rfc9110-409])
- <a id="dh-0765"></a>**DH-0765** The lab operator cannot create an arrangement, and the only change to an arrangement is a withdrawal. ([Judgement: only the close of an account changes the customer data](#dh-0772))

## Customer load

A customer load adds the customers in a file to the brand. It is the format for the seed customers of the [umbrella chart](../../../charts/cdr-lab/DESIGN.md) and of `cdrlab`.

- <a id="dh-2650"></a>**DH-2650** A customer load file is one JSON object with the field `customers`, a list of customers. ([Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="dh-2651"></a>**DH-2651** A customer in the file has the fields of [a create of a customer](#dh-0720) and, optionally, `accounts`, a list of accounts. ([Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="dh-2652"></a>**DH-2652** An account in the file has `productId` and `accountNumber` and, optionally, `displayName`, `creditLimit`, `openStatus` and `transactions`. ([Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="dh-2653"></a>**DH-2653** The load takes an account's `productName` and `productCategory` from the data holder's product with the account's `productId`. ([a `productId` is unique in the brand](product-reference-data.md#dh-0212); [Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="dh-2654"></a>**DH-2654** When the data holder has no product with an account's `productId`, the response is 400, and the `detail` names the account and identifies the customer by its position in the file. ([RFC 9457, section 3.1.4][rfc9457-detail]; [Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="dh-2655"></a>**DH-2655** Each loaded account's `bsb` is [the brand file's `bsb`](brand.md#dh-0334). ([Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="dh-2656"></a>**DH-2656** When an account's `displayName` is absent, it is the product's `name`. When the `openStatus` is absent, it is `OPEN`. ([CDS: BankingAccountV3][cds-schema-account]; [Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="dh-2657"></a>**DH-2657** A transaction in the file has the fields of [a create of a transaction](#dh-0724), except `postingDateTime`, `executionDateTime` and `valueDateTime`. It also has `age`, an RFC 3339 duration with days, hours and minutes only, for example `P3DT2H`. ([RFC 3339, appendix A][rfc3339-duration]; [Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="dh-2658"></a>**DH-2658** The load sets each transaction's `executionDateTime` to the load time minus its `age`, and sets a `POSTED` transaction's `postingDateTime` to the same time. ([the default `oldest-time` of Get Transactions For Account](banking-apis.md#dh-1085); [Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="dh-2659"></a>**DH-2659** Each customer, account and transaction in the file follows the rules for creating it. An account number of 5 digits, for example, gets 400. ([the rules of a customer and an account](#dh-0734); [the rules of a transaction](#dh-0748))
- <a id="dh-2660"></a>**DH-2660** The load creates a customer's accounts, and an account's transactions, in file order, and then closes each account with the `openStatus` `CLOSED`. ([no transaction for a closed account](#dh-0756); [Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="dh-2661"></a>**DH-2661** When the brand already has a customer with the email address of a customer in the file, the load changes nothing for that customer, even when its fields or accounts differ. ([the uniqueness of the email address](consumer-authentication.md#dh-1202); [Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040])
- <a id="dh-2662"></a>**DH-2662** The response has `customers`: for each customer in the file, in file order, the `customerNumber` and `created`. `created` is `true` when the load created the customer and `false` when the customer already existed. ([Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040])
- <a id="dh-2663"></a>**DH-2663** When two customers in the file have the same email address, ignoring case, the response is 400. ([the uniqueness of the email address](consumer-authentication.md#dh-1202))
- <a id="dh-2664"></a>**DH-2664** When a new customer's account has the BSB and account number of another account in the brand or in the file, the response is 409. ([the uniqueness of the BSB and the account number](#dh-0740))
- <a id="dh-2665"></a>**DH-2665** Integrity: when a customer load's response is not 200, the load creates 0 customers, 0 accounts and 0 transactions. ([Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040])
- <a id="dh-2666"></a>**DH-2666** Integrity: a second load of the same file creates 0 customers, 0 accounts and 0 transactions, and its response sets `created` to `false` for every customer. ([Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040])
- <a id="dh-2668"></a>**DH-2668** Integrity: loading the same file into two new data holders of the same brand produces the same customers. Each customer has the same fields, the same accounts by BSB and account number, and the same transactions in the same order with the same `age`. ([Judgement: seed customers under their brand (ADR 0041)][adr-0041])

## Judgements

### <a id="dh-0770"></a>DH-0770 An operator interface for the customer data of the lab

- Kind: choice
- Basis: Step 3.3. The CDS defines no interface for a data holder's customer data. A production data holder takes the data from its banking systems.
- Reason: The lab needs invented customers, accounts and transactions for each test. A JSON API on the internal listener lets a lab user and the conformance suite create them without using the CDR APIs.

### <a id="dh-0771"></a>DH-0771 Only the required CDS fields and the named optional fields

- Kind: choice
- Basis: Step 3.3. The CDS marks many schema fields as optional ([CDS: BankingTransactionDetailV3][cds-schema-transaction-detail]).
- Reason: The required CDS schema fields, plus the optional fields that this specification names, are enough for a data recipient to test every API in scope. Add a field when the lab needs it. The lab has no data to migrate, because a reset is simple.

### <a id="dh-0772"></a>DH-0772 Only the close of an account changes the customer data

- Kind: choice
- Basis: Step 3.3. The CDS has no rule for changing customer data.
- Reason: A closed account lets a data recipient test `openStatus` and its filter. No other requirement needs a change, and resetting the lab is simple.

### <a id="dh-0773"></a>DH-0773 Two decimal digits in an amount from the lab operator

- Kind: choice
- Basis: Step 3.3. An AmountString has 2 decimal digits or more, and more only when necessary ([CDS: Common Field Types][cds-common-field-types]).
- Reason: The data holder holds AUD only, which never needs more than 2 digits. Whole cents make the balance arithmetic exact without a decimal library.

### <a id="dh-0774"></a>DH-0774 No mask of the account number for the lab operator

- Kind: choice
- Basis: Step 3.3. The mask is a rule for data that a consumer or a data recipient sees ([CDS: Common Field Types][cds-common-field-types]).
- Reason: The lab operator supplied the number, so a mask hides nothing, and the lab operator must be able to find an account by its number.

### <a id="dh-0775"></a>DH-0775 The client name of an arrangement at the confirmation

- Kind: choice
- Basis: Step 3.1. Rule 9.3 requires a record of each authorisation ([CDR Rules][cdr-rules]), and the authorisation page showed this name to the consumer.
- Reason: A record that changes with the registration is not a record of the authorisation. The name also survives a `DELETE` of the registration.

### <a id="dh-2620"></a>DH-2620 Only the NPP extension in the extended data

- Kind: choice
- Basis: Step 3.3. In `extendedData`, the `extensionUType` is optional, and its only value is `nppPayload` ([CDS: BankingTransactionDetailV3][cds-schema-transaction-detail]). The `nppPayload` is mandatory when the `extensionUType` is `nppPayload`.
- Reason: The CDS defines extended data only for NPP service overlays. A required `extensionUType` gives `extendedData` one shape and one set of validation rules. A transaction that is not an NPP payment has no `extendedData`.

### <a id="dh-2667"></a>DH-2667 A body limit of 1 MiB for a customer load

- Kind: choice
- Basis: Step 3.2. A Kubernetes ConfigMap holds at most 1 MiB ([Kubernetes: ConfigMaps][k8s-configmap]). The umbrella chart passes a brand's customers to its load in a ConfigMap.
- Reason: A seed that fits in its ConfigMap then fits in one request. The other operations keep their 64 KiB limit, because each creates one record.

[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[adr-0040]: ../../../docs/adr/0040-add-participants-and-customers-with-add-only-loads-of-the-operator-interfaces-from-cdrlab-and-from-the-umbrella-values.md
[adr-0041]: ../../../docs/adr/0041-give-the-seed-customers-of-a-brand-under-that-brand-with-accounts-that-name-a-product-of-the-brand-and-transaction-times-relative-to-the-load.md
[cds-schema-account]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingaccountv3
[k8s-configmap]: https://kubernetes.io/docs/concepts/configuration/configmap/
[rfc3339-duration]: https://www.rfc-editor.org/rfc/rfc3339#appendix-A
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-withdrawal-standards]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#withdrawal-standards
[cds-product-categories]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#product-categories
[cds-common-field-types]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#common-field-types
[cds-schema-transaction-detail]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingtransactiondetailv3
[cds-arrangement-id]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-arrangement-id
[rfc5321-mailbox]: https://www.rfc-editor.org/rfc/rfc5321#section-4.1.2
[rfc9110-404]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.5
[rfc9110-409]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.10
[rfc9457]: https://www.rfc-editor.org/rfc/rfc9457
[rfc9457-detail]: https://www.rfc-editor.org/rfc/rfc9457#section-3.1.4
