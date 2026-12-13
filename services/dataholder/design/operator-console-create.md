# Mock data holder: Operator console actions and create forms

This area specifies the lab-only operator console's actions and create forms. The [operator console](operator-console.md) specifies the views, the presentation and the listener.

## Actions

The [web platform package](../../../web/packages/web-platform/DESIGN.md) specifies how an action reports a refusal, refreshes and shows its result: [the `detail` of a refusal in the action's dialog or form](../../../web/packages/web-platform/DESIGN.md#wcon-0014), [the current state after each action](../../../web/packages/web-platform/DESIGN.md#wcon-0015) and [a success result in a toast](../../../web/packages/web-platform/DESIGN.md#wcon-0016). The design system specifies that [the UI never resends an action by itself](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0301).

- <a id="dh-1443"></a>**DH-1443** The console performs these operator interface actions under the same rules. ([Judgement: an operator interface for lab customer data](operator-interface.md#dh-0770))
  - [create a customer](operator-interface.md#dh-0720)
  - [create an account for a customer](operator-interface.md#dh-0722)
  - [create a transaction for an open account](operator-interface.md#dh-0724)
  - [close an account](operator-interface.md#dh-0723)
  - [withdraw an authorisation for a customer](operator-interface.md#dh-0727)
- <a id="dh-1444"></a>**DH-1444** Before a close or a withdrawal, the console asks the lab operator to confirm, because neither can be reversed. ([WCAG 2.2, SC 3.3.4][wcag-3-3-4])
- <a id="dh-1445"></a>**DH-1445** The confirmation for closing a customer's last open account names each arrangement that ends and says that the data holder sends a notice for each one. ([the end of eligibility](end-of-an-arrangement.md#dh-0918); [Judgement: the confirmation names each arrangement that a close ends](#dh-1516))
- <a id="dh-1446"></a>**DH-1446** The confirmation for a withdrawal names the arrangement and its software product, and says that the withdrawal cannot be reversed and that the data holder sends a notice to the data recipient. ([WCAG 2.2, SC 3.3.4][wcag-3-3-4]; [the notice to the data recipient](end-of-an-arrangement.md#dh-0924))
- <a id="dh-1447"></a>**DH-1447** The console offers only the actions that the rules permit for the record's current state. The [console API](operator-console-api.md#dh-1643) supplies these actions, so the UI holds no copy of the rules. ([Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])

## Create forms

- <a id="dh-1452"></a>**DH-1452** Each create is a form on its own page, with its own URL, and a form's URL is never a record's URL. ([Judgement: the same action and form rules in each console](#dh-1517))
- <a id="dh-1453"></a>**DH-1453** Each create form follows these rules. ([WCAG 2.2, SC 3.3.1][wcag-3-3-1]; [SC 3.3.2][wcag-3-3-2]; [SC 3.3.3][wcag-3-3-3]; [SC 2.4.3][wcag-2-4-3]; [GOV.UK Design System: Error summary][govuk-error-summary]; [GOV.UK Design System: Question pages][govuk-question-pages]; [Judgement: the same action and form rules in each console](#dh-1517))
  - Each field that the console API schema does not require is an [optional field](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0326).
  - The console [trims white space from the ends of each value](../../../web/packages/web-platform/DESIGN.md#wcon-0008) and omits an optional field that has no value from the request.
  - The console does not check the values; the data holder checks each one.
  - When the data holder refuses a field's value, the console shows the field error's `detail` as that field's error message.
  - After a refusal, the form shows the [error summary](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0327), which includes the problem's `detail`. A refusal that names no field appears only in the summary.
  - After a refusal, the form keeps each value that the lab operator entered.
  - While the request runs, the form is [busy](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0323).
  - After a success, the console goes to the page that the create returns, and focus moves to that page's heading.
  - Each form has a ["Cancel" link](../../../web/packages/ui/design/forms-and-dialogs.md#ui-0321) back to the page that opened it. Cancelling sends no request and needs no confirmation.
- <a id="dh-1454"></a>**DH-1454** The customer list has the action "Create customer". ([create a customer](operator-interface.md#dh-0720))
- <a id="dh-1455"></a>**DH-1455** After a customer is created, the console goes to the new customer's detail, and the toast shows the new customer number. ([Judgement: the customer number in the toast](#dh-1518))
- <a id="dh-1456"></a>**DH-1456** A customer's detail has the action "Create account", even when the customer has no open account. ([Judgement: a new account for each customer](#dh-1519))
- <a id="dh-1457"></a>**DH-1457** After an account is created, the console goes to the customer's detail, which shows the new account, and the toast shows the new account's display name. ([Judgement: a new account for each customer](#dh-1519))
- <a id="dh-1458"></a>**DH-1458** The account form offers the `productCategory` values as a list. The values are those of `BankingProductCategoryV2` in the target CDS version, and the console API's OpenAPI document defines them. ([CDS: Product Categories][cds-product-categories]; [a product category of the operator interface](operator-interface.md#dh-0738))
- <a id="dh-1459"></a>**DH-1459** When the console API permits creating a transaction for an account, the account's transactions have the action "Create transaction", which is a link to the form, not a confirmation. ([Judgement: create a transaction from the transaction list](#dh-1520))
- <a id="dh-1460"></a>**DH-1460** After a transaction is created, the console goes to the first page of the account's transactions, and the toast shows the new transaction's description. ([Judgement: create a transaction from the transaction list](#dh-1520))
- <a id="dh-1461"></a>**DH-1461** The transaction form has a select for each of these fields, with no value selected initially. ([CDS: BankingTransactionDetailV3][cds-schema-transaction-detail]; [Judgement: the same action and form rules in each console](#dh-1517))
  - `type`
  - `status`
  - `extendedData.extensionUType`
  - `extendedData.nppPayload.service`
- <a id="dh-1462"></a>**DH-1462** The `extendedData` fields form one group, with a legend, and the group is always open. ([Judgement: the extended data in a group that is always open](#dh-1521))
- <a id="dh-1463"></a>**DH-1463** The console sends `extendedData` only when a field in the group has a value. ([Judgement: the extended data in a group that is always open](#dh-1521))
- <a id="dh-1464"></a>**DH-1464** The lab operator enters each transaction time in a native date-time control, in the browser's time zone, with seconds, and the console sends each time in UTC. ([Judgement: UTC for all times (ADR 0012)][adr-0012]; [Judgement: local time with seconds in the form, sent in UTC](#dh-1522))

## Judgements

### <a id="dh-1516"></a>DH-1516 The confirmation names each arrangement that a close ends

- Kind: choice
- Basis: Step 3.3. Closing the last open account ends every arrangement of the customer ([the end of eligibility](end-of-an-arrangement.md#dh-0918)).
- Reason: The close changes records that the lab operator did not select, so the lab operator must see them first.

### <a id="dh-1517"></a>DH-1517 The same action and form rules in each console

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC has a rule for a lab operator tool. The Register console has the same rules for its actions, forms and URLs.
- Reason: The lab operator learns one behaviour for both consoles. A form on its own page has room for a record's many fields, and a link or a reload shows the same view. A form that keeps its values after a refusal preserves the lab operator's work.

### <a id="dh-1518"></a>DH-1518 The customer number in the toast

- Kind: choice
- Basis: Step 3.3. The data holder creates the customer number ([the customer number](consumer-authentication.md#dh-1201)).
- Reason: The lab operator did not enter the customer number and needs it to find the customer again.

### <a id="dh-1519"></a>DH-1519 A new account for each customer

- Kind: choice
- Basis: Step 3.3. A closed account cannot reopen ([only the close of an account changes the customer data](operator-interface.md#dh-0772)).
- Reason: Each customer can get a new account. The data holder creates the account ID, and the lab operator does not need it to find the account.

### <a id="dh-1520"></a>DH-1520 Create a transaction from the transaction list

- Kind: choice
- Basis: Step 3.3. Only an open account gets a transaction ([create a transaction](operator-interface.md#dh-0724)).
- Reason: A create changes no other record, so it needs no confirmation. The console API has no transaction detail, and the list shows every field.

### <a id="dh-1521"></a>DH-1521 The extended data in a group that is always open

- Kind: choice
- Basis: Step 3.3. The design system has no collapsible group of fields ([the form fields of the design system](../../../web/packages/ui/design/forms-and-dialogs.md)).
- Reason: A collapsed group hides its field errors and the targets of the error summary links. The group's values are the only sign that the lab operator wants it, so an empty group sends nothing.

### <a id="dh-1522"></a>DH-1522 Local time with seconds in the form, sent in UTC

- Kind: choice
- Basis: Step 3.3. The API receives each time in UTC, and the UI shows each time in the browser's time zone ([ADR 0012][adr-0012]).
- Reason: The lab operator thinks of a test time in local time, and the browser's control returns a valid local time or no value. Seconds make every CDS time available.

[cds-schema-transaction-detail]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingtransactiondetailv3
[cds-product-categories]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#product-categories
[adr-0012]: ../../../docs/adr/0012-utc-for-all-times.md
[adr-0014]: ../../../docs/adr/0014-web-uis-as-embedded-react-single-page-applications.md
[wcag-2-4-3]: https://www.w3.org/TR/WCAG22/#focus-order
[wcag-3-3-1]: https://www.w3.org/TR/WCAG22/#error-identification
[wcag-3-3-2]: https://www.w3.org/TR/WCAG22/#labels-or-instructions
[wcag-3-3-3]: https://www.w3.org/TR/WCAG22/#error-suggestion
[wcag-3-3-4]: https://www.w3.org/TR/WCAG22/#error-prevention-legal-financial-data
[wcag-4-1-3]: https://www.w3.org/TR/WCAG22/#status-messages
[govuk-error-summary]: https://design-system.service.gov.uk/components/error-summary/
[govuk-question-pages]: https://design-system.service.gov.uk/patterns/question-pages/
