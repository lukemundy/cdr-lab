# Mock data holder: Operator console API

This area specifies the operator console's API. The console API is JSON over HTTP on the internal listener, alongside the console, and only the console uses it. It follows the [web UI library](../../../pkg/platform/consolehttp/DESIGN.md): [the `/api/` prefix](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0011), [404 for a path that is not an operation](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0012), [the page parameters](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0014), [the page sizes](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0015), [400 for an invalid page](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0016) and [an empty parameter counts as absent](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0017). The [operator console](operator-console.md) specifies the UI.

## Operations

| ID | Action | Method and path | Success | Source |
|---|---|---|---|---|
| <a id="dh-1600"></a>**DH-1600** | Read the brand | `GET /api/brand` | 200 | [Judgement: a web UI for the lab operator (ADR 0014)][adr-0014] |
| <a id="dh-1601"></a>**DH-1601** | Read the overview | `GET /api/overview` | 200 | [Judgement: a web UI for the lab operator (ADR 0014)][adr-0014] |
| <a id="dh-1602"></a>**DH-1602** | List the customers | `GET /api/customers` | 200 | [Judgement: a web UI for the lab operator (ADR 0014)][adr-0014] |
| <a id="dh-1603"></a>**DH-1603** | Create a customer | `POST /api/customers` | 201 | [operator interface: create a customer](operator-interface.md#dh-0720) |
| <a id="dh-1604"></a>**DH-1604** | Read a customer | `GET /api/customers/{customerNumber}` | 200 | [Judgement: a web UI for the lab operator (ADR 0014)][adr-0014] |
| <a id="dh-1605"></a>**DH-1605** | Create an account | `POST /api/customers/{customerNumber}/accounts` | 201 | [operator interface: create an account](operator-interface.md#dh-0722) |
| <a id="dh-1606"></a>**DH-1606** | Close an account | `POST /api/customers/{customerNumber}/accounts/{accountId}/close` | 204 | [operator interface: close an account](operator-interface.md#dh-0723) |
| <a id="dh-1607"></a>**DH-1607** | List an account's transactions | `GET /api/customers/{customerNumber}/accounts/{accountId}/transactions` | 200 | [Judgement: a web UI for the lab operator (ADR 0014)][adr-0014] |
| <a id="dh-1608"></a>**DH-1608** | Create a transaction | `POST /api/customers/{customerNumber}/accounts/{accountId}/transactions` | 201 | [operator interface: create a transaction](operator-interface.md#dh-0724) |
| <a id="dh-1609"></a>**DH-1609** | Withdraw an authorisation | `POST /api/customers/{customerNumber}/arrangements/{arrangementId}/withdraw` | 204 | [operator interface: withdraw an authorisation](operator-interface.md#dh-0727) |
| <a id="dh-1610"></a>**DH-1610** | List the registrations | `GET /api/registrations` | 200 | [Judgement: a web UI for the lab operator (ADR 0014)][adr-0014] |
| <a id="dh-1611"></a>**DH-1611** | Read a registration | `GET /api/registrations/{clientId}` | 200 | [Judgement: a web UI for the lab operator (ADR 0014)][adr-0014] |
| <a id="dh-1612"></a>**DH-1612** | List a registration's arrangements | `GET /api/registrations/{clientId}/arrangements` | 200 | [Judgement: a web UI for the lab operator (ADR 0014)][adr-0014] |
| <a id="dh-1613"></a>**DH-1613** | Read the participant statuses of the software products | `GET /api/software-product-statuses` | 200 | [CDS: Metadata Cache Management][cds-metadata-cache] |

## Requests and errors

- <a id="dh-1614"></a>**DH-1614** An OpenAPI 3.0 document in the data holder directory defines the console API, and tests in the data holder check each response against it. ([ADR 0017][adr-0017]; [ADR 0019][adr-0019])
- <a id="dh-1615"></a>**DH-1615** Each object schema in the OpenAPI document forbids properties that it does not name. ([ADR 0017][adr-0017])
- <a id="dh-1616"></a>**DH-1616** Console API paths have no version. The overview path, for example, is `/api/overview`. ([Judgement: the UI and the API ship together (ADR 0014)][adr-0014])
- <a id="dh-1617"></a>**DH-1617** The console API ignores unknown query parameters, so `GET /api/registrations?colour=red` returns the list, for example. ([Judgement: an unknown query parameter is ignored](#dh-1680))
- <a id="dh-1618"></a>**DH-1618** An error response is a [problem details](../../../docs/spec/glossary.md#problem-details) body with [the type `about:blank`](../../../pkg/platform/problem/DESIGN.md#prob-0001), except a refusal with field errors. ([RFC 9457][rfc9457])
- <a id="dh-1619"></a>**DH-1619** Error status codes match the operator interface: 400 for an invalid request, 404 for a record that does not exist, 409 for a change that the rules do not currently permit, and 413 for a body over its limit. ([operator interface: a body that is not valid](operator-interface.md#dh-0730); [RFC 9110, section 15.5.10][rfc9110-409]; [the status of a body over its limit](../../../pkg/platform/problem/DESIGN.md#prob-0012))
- <a id="dh-1620"></a>**DH-1620** An invalid request body gets 400. For example, a body is invalid when it has [a field that the operation does not accept](../../../pkg/platform/jsonhttp/DESIGN.md#body-0001) or [a second JSON value](../../../pkg/platform/jsonhttp/DESIGN.md#body-0002). ([RFC 9110, section 15.5.1][rfc9110-400])
- <a id="dh-1621"></a>**DH-1621** A request body is 64 KiB or less for a create and 16 KiB or less for a close. A larger body gets 413. ([the status of a body over its limit](../../../pkg/platform/problem/DESIGN.md#prob-0012); [Judgement: a body limit for each operation, with 413](#dh-1681))
- <a id="dh-1622"></a>**DH-1622** A customer, account, arrangement or registration that does not exist gets 404, and the `detail` omits its identifier. ([RFC 9110, section 15.5.5][rfc9110-404]; [operator interface: no value of the request in a detail](operator-interface.md#dh-0731))
- <a id="dh-1623"></a>**DH-1623** Customer, account, transaction and arrangement fields have the operator interface's names. An account has `accountId`, for example. ([operator interface: the fields of an arrangement](operator-interface.md#dh-0758); [Judgement: only the required CDS fields and the named optional fields](operator-interface.md#dh-0771))
- <a id="dh-1624"></a>**DH-1624** Telemetry: the console API sends no request body to telemetry. The telemetry library specifies [the route pattern of a path](../../../pkg/platform/telemetry/DESIGN.md#tele-0005) and [the redacted query string](../../../pkg/platform/telemetry/DESIGN.md#tele-0007). ([ADR 0006][adr-0006])

## Lists

- <a id="dh-1625"></a>**DH-1625** The customer list, an account's transactions and a registration's arrangements are paged. ([Judgement: pages only for the lists that grow](#dh-1682))
- <a id="dh-1626"></a>**DH-1626** A customer's accounts and arrangements, the registrations and the participant statuses are each returned in one response, without pages. ([Judgement: pages only for the lists that grow](#dh-1682))
- <a id="dh-1627"></a>**DH-1627** An account's transactions are newest first. ([Judgement: pages only for the lists that grow](#dh-1682))
- <a id="dh-1628"></a>**DH-1628** A search of the customer list matches part of the customer number, first name, last name or email address, regardless of case. `jane` finds `Jane@example.test`, for example. ([Judgement: a search of the customers by customer number, name or email address](operator-console.md#dh-1503))
- <a id="dh-1629"></a>**DH-1629** The customer list is sorted by one of these values, then by customer number. The default is the last name. ([Judgement: the sort rules of the Register console, and sorts by a count](#dh-1683))
  - the last name
  - the customer number
  - the time of the last change
  - the number of open accounts
  - the number of arrangements that have not ended
- <a id="dh-1630"></a>**DH-1630** An arrangement has not ended when it has no end and its sharing ends after the request time. ([Judgement: the count ends an arrangement at the end of its sharing](operator-console.md#dh-1502))
- <a id="dh-1631"></a>**DH-1631** The registrations are sorted by one of these values, then by client ID. The default is the `client_name`. ([Judgement: the sort rules of the Register console, and sorts by a count](#dh-1683); [Judgement: the client name as the default order of the registrations](#dh-1684); [Judgement: counts of the arrangements that did not end and of all arrangements](operator-console.md#dh-1509))
  - the `client_name`
  - the time of the registration
  - the number of the client ID's arrangements that have not ended
  - the total number of the client ID's arrangements
- <a id="dh-1632"></a>**DH-1632** The participant statuses can be filtered by registration: all (the default), registered or not registered. ([CDS: Metadata Cache Management][cds-metadata-cache])
- <a id="dh-1633"></a>**DH-1633** The participant statuses are sorted by name (the default) or by status, then by software product ID. ([Judgement: the sort rules of the Register console, and sorts by a count](#dh-1683))
- <a id="dh-1634"></a>**DH-1634** When the participant statuses are sorted by name, every software product with no registration comes after the registered software products, in both directions. ([Judgement: a software product with no registration after the names](#dh-1685))
- <a id="dh-1635"></a>**DH-1635** A registration's arrangements are every arrangement of its client ID, even an arrangement that has ended. ([Judgement: the arrangements of a registration in a table with pages, newest first](operator-console.md#dh-1511))
- <a id="dh-1636"></a>**DH-1636** Each arrangement of a registration has its `arrangementId`, the customer number, the customer's `firstName` and `lastName`, the status, the confirmation time and the end of the sharing. ([Judgement: the name and the customer number of the customer, with no email address](operator-console.md#dh-1512))
- <a id="dh-1637"></a>**DH-1637** A registration's arrangements are newest first by confirmation time, then by `arrangementId`. ([Judgement: the arrangements of a registration in a table with pages, newest first](operator-console.md#dh-1511))
- <a id="dh-1638"></a>**DH-1638** A registration's detail does not include its arrangements. ([Judgement: the arrangements of a registration in a table with pages, newest first](operator-console.md#dh-1511))

## Customers, arrangements and registrations

- <a id="dh-1639"></a>**DH-1639** A customer's detail returns, for each arrangement, its client ID and whether a registration currently has that client ID. ([Judgement: an arrangement links only to the registration with its client ID](operator-console.md#dh-1508))
- <a id="dh-1640"></a>**DH-1640** An arrangement's status is `ENDED` after an event ends it, and at and after the end of its sharing. Otherwise it is `CURRENT`. ([the end of an arrangement](end-of-an-arrangement.md#dh-0900); [Judgement: the console API gives `CURRENT` or `ENDED` for each arrangement](#dh-1686))
- <a id="dh-1641"></a>**DH-1641** An arrangement has `endedAt` and `endReason` only when an event ended it. ([operator interface: the end of an arrangement](operator-interface.md#dh-0760); [Judgement: the console API gives `CURRENT` or `ENDED` for each arrangement](#dh-1686))
- <a id="dh-1642"></a>**DH-1642** A registration has these fields, and the list and the detail return the same object. ([CDS: Dynamic Client Registration][cds-dcr-endpoints]; [Judgement: one registration object, with the metadata apart from the console values](#dh-1687))
  - `registeredAt`: the time of the software product's last registration
  - `lastUpdated`: the time of the last `PUT`, or `registeredAt` before any `PUT`
  - `softwareProductStatus`, when the data holder has a status
  - `metadata`: every value of the registration, under the registration metadata names, except `software_statement`

## Actions

- <a id="dh-1643"></a>**DH-1643** A customer's detail returns, for each account and arrangement, the actions that the rules currently permit. The data holder works them out with the same rules as the change itself. ([Judgement: the console API gives the permitted actions](#dh-1688))
- <a id="dh-1644"></a>**DH-1644** The action that closes a customer's last open account lists each arrangement that the close ends. ([the end of eligibility](end-of-an-arrangement.md#dh-0918); [Judgement: the console API gives the permitted actions](#dh-1688))
- <a id="dh-1645"></a>**DH-1645** An open account also has the action `create-transaction`, which ends no arrangement. A closed account lacks it. ([operator interface: no transaction for a closed account](operator-interface.md#dh-0756); [Judgement: the console API gives the permitted actions](#dh-1688))
- <a id="dh-1646"></a>**DH-1646** An arrangement's withdraw action lists that arrangement as the only arrangement that ends. ([Judgement: the console API gives the permitted actions](#dh-1688))
- <a id="dh-1647"></a>**DH-1647** An action or a create sends no record version. ([Judgement: the state of the record in place of a version](#dh-1689))
- <a id="dh-1648"></a>**DH-1648** When the record's state does not currently permit an action, the response is 409 and the data holder changes nothing. Closing a closed account, for example, gets 409. ([operator interface: a close of a closed account](operator-interface.md#dh-0747); [Judgement: the state of the record in place of a version](#dh-1689))
- <a id="dh-1649"></a>**DH-1649** A withdrawal sends no body. ([Judgement: the state of the record in place of a version](#dh-1689))
- <a id="dh-1650"></a>**DH-1650** A close sends the `arrangementId` of each arrangement that its confirmation named, or an empty list when the confirmation named none. ([Judgement: the state of the record in place of a version](#dh-1689))
- <a id="dh-1651"></a>**DH-1651** When a close would now end different arrangements, the response is 409 and the data holder changes nothing. The `detail` says that the customer changed and that the operator must review the new state. ([Judgement: the state of the record in place of a version](#dh-1689))
- <a id="dh-1652"></a>**DH-1652** The data holder determines the arrangements that a close ends under the same rules as the end itself, in the same transaction as the close. ([the end of eligibility](end-of-an-arrangement.md#dh-0918))
- <a id="dh-1653"></a>**DH-1653** A create returns 201 with no body and a `Location` header with the new record's path in the console API. A new customer's path, for example, is `/api/customers/{customerNumber}`. ([RFC 9110, section 15.3.2][rfc9110-201])
- <a id="dh-1654"></a>**DH-1654** A new transaction's path is `/api/customers/{customerNumber}/accounts/{accountId}/transactions/{transactionId}`. The console API has no `GET` for it. ([RFC 9110, section 15.3.2][rfc9110-201]; [Judgement: a `Location` for a new transaction, with no `GET` of it](#dh-1690))
- <a id="dh-1655"></a>**DH-1655** A close or a withdrawal returns 204 with no body. ([RFC 9110, section 15.3.5][rfc9110-204])
- <a id="dh-1656"></a>**DH-1656** When the data holder refuses a value in a create, the response is 400, with a [field error](../../../pkg/platform/problem/DESIGN.md#prob-0003) for each value that the [operator interface](operator-interface.md#dh-0734) rules refuse. ([Judgement: each field error shows at its field](../../../pkg/platform/problem/DESIGN.md#prob-0009))
- <a id="dh-1657"></a>**DH-1657** A value in an invalid format also gets a field error. A `creditLimit` that is not an AmountString, or a time that is not an RFC 3339 date-time, gets a field error, for example. ([operator interface: the format of an amount](operator-interface.md#dh-0741); [CDS: Common Field Types][cds-common-field-types])
- <a id="dh-1658"></a>**DH-1658** Each field error's `detail` is the `detail` that the operator interface defines for that rule. ([operator interface: a body that is not valid](operator-interface.md#dh-0730))
- <a id="dh-1659"></a>**DH-1659** The field error for a rule that involves two fields is at the absent field. A `POSTED` transaction with no `postingDateTime`, for example, has its field error at `postingDateTime`. ([Judgement: a field error at the absent field of a rule of two fields](#dh-1691))
- <a id="dh-1660"></a>**DH-1660** Creating an account with another account's `bsb` and `accountNumber` gets 409, with one field error at `accountNumber`. The data holder changes nothing. ([operator interface: a unique BSB and account number](operator-interface.md#dh-0740); [Judgement: a value that a different record has gives a field error at that value](#dh-1692))
- <a id="dh-2621"></a>**DH-2621** Creating a customer with another customer's `emailAddress` gets 409, with one field error at `emailAddress`. The data holder changes nothing. ([operator interface: a unique email address](operator-interface.md#dh-0736); [Judgement: a value that a different record has gives a field error at that value](#dh-1692))

## Overview

- <a id="dh-1661"></a>**DH-1661** The overview returns the counts and the 10 newest changes in one response, from one read of the database. ([Judgement: one read for the overview](#dh-1693))
- <a id="dh-1662"></a>**DH-1662** The overview's changes are newest first. ([Judgement: no transactions or notices in the changes of the overview](operator-console.md#dh-1501))
- <a id="dh-1663"></a>**DH-1663** Each change in the overview has `time` (UTC) and `kind`, plus these fields when the kind has them. ([Judgement: no transactions or notices in the changes of the overview](operator-console.md#dh-1501); [ADR 0012][adr-0012])
  - `customerNumber`
  - `clientId`, `clientName` and `clientRegistered` (whether a registration currently has the client ID)
  - `productName`
  - `sharingEndsAt`
  - `endReason` and `withdrawalMethod`
- <a id="dh-1664"></a>**DH-1664** The overview has no customer name or email address, no account display name and no account number. ([Judgement: an overview of counts and newest changes, with no personal information](operator-console.md#dh-1500))

## Judgements

### <a id="dh-1680"></a>DH-1680 An unknown query parameter is ignored

- Kind: choice
- Basis: Step 3.3. The CDS has no rule for the console API, and RFC 9110 has no rule for an unknown query parameter.
- Reason: A query parameter changes no record, so a refusal protects nothing, and reading only the known parameters is simplest. The Register console API has the same rule.

### <a id="dh-1681"></a>DH-1681 A body limit for each operation, with 413

- Kind: choice
- Basis: Step 3.2. A server refuses content larger than it accepts with 413 ([RFC 9110, section 15.5.14][rfc9110-413]).
- Reason: A customer, an account or a transaction is a few kilobytes at most, and a close carries a list of arrangement IDs. A small limit stops a large body before the data holder decodes it. The data holder's CDS APIs return [the same 413](api-standards.md#dh-0453), so a client sees one status on every interface.

### <a id="dh-1682"></a>DH-1682 Pages only for the lists that grow

- Kind: choice
- Basis: Step 3.3. The CDS has no rule for the console API.
- Reason: The lab can have many customers, an account can have many transactions, and a software product can have many arrangements. A customer has few accounts and arrangements, and the lab has few registrations, so one response is simplest for them.

### <a id="dh-1683"></a>DH-1683 The sort rules of the Register console, and sorts by a count

- Kind: choice
- Basis: Step 3.3. The Register console sets the rules: text in byte order, names compared regardless of case, and the record identifier last ([Judgement: sorts in byte order, and then by the legal entity ID](../../register/design/operator-console-api.md#reg-1174)).
- Reason: The same rules apply in both consoles. Sorting by a count lets the operator find the most used records. The data holder calculates the count of arrangements that have not ended at request time, because it depends on the time of the request.

### <a id="dh-1684"></a>DH-1684 The client name as the default order of the registrations

- Kind: choice
- Basis: Step 3.3. The CDS defines no order for the registrations.
- Reason: The operator finds a software product by its name. The client ID makes the order stable.

### <a id="dh-1685"></a>DH-1685 A software product with no registration after the names

- Kind: choice
- Basis: Step 3.3. The CDS defines no order for the participant statuses.
- Reason: The registered software products are the ones that the operator looks for. A name that does not exist has no place in the name order.

### <a id="dh-1686"></a>DH-1686 The console API gives `CURRENT` or `ENDED` for each arrangement

- Kind: choice
- Basis: Step 3.3. An arrangement ends at the end of its sharing even with no event ([the end of an arrangement](end-of-an-arrangement.md#dh-0900)).
- Reason: The console shows each record's status, and the UI holds no copy of the rules. The operator interface defines no reason for the end of the sharing, so the console API does not invent one.

### <a id="dh-1687"></a>DH-1687 One registration object, with the metadata apart from the console values

- Kind: choice
- Basis: Step 3.3. The CDS defines the names of the registration metadata ([CDS: Dynamic Client Registration][cds-dcr-endpoints]).
- Reason: The console values are not metadata, so they stay out of the object that uses the CDS names. The SSA is a signed token, and the console shows no tokens. One object for the list and the detail is simplest, because the lab has few registrations.

### <a id="dh-1688"></a>DH-1688 The console API gives the permitted actions

- Kind: choice
- Basis: Step 3.3. The rules for an action live in the domain ([ADR 0013][adr-0013]).
- Reason: A copy of the rules in the UI can offer an action, or show a confirmation, that is wrong. The account's state decides whether a transaction can be created, so that action sits with the account's other actions.

### <a id="dh-1689"></a>DH-1689 The state of the record in place of a version

- Kind: choice
- Basis: Step 3.3. Customers, accounts and transactions have no history or version, and a customer and a transaction cannot change ([operator interface: no change of a customer or a transaction](operator-interface.md#dh-0745)).
- Reason: A close or a withdrawal changes only an open record, so the state refuses a second one. Closing a different account can make a close end arrangements that its confirmation did not name, and the arrangements in the request guard against this without a customer version. A withdrawal ends only the arrangement in its path, so no other change can make its effect differ from its confirmation.

### <a id="dh-1690"></a>DH-1690 A `Location` for a new transaction, with no `GET` of it

- Kind: choice
- Basis: Step 3.2. The `Location` of a 201 identifies the new resource ([RFC 9110, section 15.3.2][rfc9110-201]).
- Reason: The list path does not identify one transaction. The list shows every field, so a `GET` for one transaction would add a second view of the same data, and the UI would not read it.

### <a id="dh-1691"></a>DH-1691 A field error at the absent field of a rule of two fields

- Kind: choice
- Basis: Step 3.2. A UI shows an input error at the field that has the error ([WCAG 2.2, SC 3.3.1][wcag-3-3-1]).
- Reason: The status and the sign of the amount are usually correct. The operator fixes the problem by filling in the absent field, so the error shows at that field. The fields are `postingDateTime` for a `POSTED` transaction, `executionDateTime` for a `PENDING` transaction, and `extendedData.payee` or `extendedData.payer` for the sign of the amount.

### <a id="dh-1692"></a>DH-1692 A value that a different record has gives a field error at that value

- Kind: choice
- Basis: Step 3.3. The operator interface returns these 409 responses without a field error ([operator interface: a unique email address](operator-interface.md#dh-0736); [operator interface: a unique BSB and account number](operator-interface.md#dh-0740)).
- Reason: A field error shows the operator which value to correct. A brand's accounts usually share a few BSBs, so the error for a BSB and account number pair is at `accountNumber`. The Register console API also returns 409 with a field error for an identifier that another record already has.

### <a id="dh-1693"></a>DH-1693 One read for the overview

- Kind: choice
- Basis: Step 3.3. The CDS has no rule for the console API.
- Reason: Two of the counts from the lists need every page of the customers. Counts and changes from one read agree with each other.

[adr-0006]: ../../../docs/adr/0006-telemetry.md
[adr-0012]: ../../../docs/adr/0012-utc-for-all-times.md
[adr-0013]: ../../../docs/adr/0013-hexagonal-architecture-with-an-internal-composition-root.md
[adr-0014]: ../../../docs/adr/0014-web-uis-as-embedded-react-single-page-applications.md
[adr-0017]: ../../../docs/adr/0017-console-api-contracts-in-openapi.md
[adr-0019]: ../../../docs/adr/0019-limit-the-conformance-suite-to-cdr-conformance.md
[cds-common-field-types]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#common-field-types
[cds-dcr-endpoints]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#dynamic-client-registration-endpoints
[cds-metadata-cache]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#metadata-cache-management
[rfc9110-201]: https://www.rfc-editor.org/rfc/rfc9110#name-201-created
[rfc9110-204]: https://www.rfc-editor.org/rfc/rfc9110#section-15.3.5
[rfc9110-400]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.1
[rfc9110-404]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.5
[rfc9110-409]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.10
[rfc9110-413]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.14
[rfc9457]: https://www.rfc-editor.org/rfc/rfc9457
[wcag-3-3-1]: https://www.w3.org/TR/WCAG22/#error-identification
