# Mock data holder: Operator console

This area specifies the lab-only operator console: its functions, presentation, listener and security. The console's [actions and create forms](operator-console-create.md) are a separate area, and the [console API](operator-console-api.md) supplies its data and actions.

## Scope

- <a id="dh-1400"></a>**DH-1400** The operator console is a web UI for the lab operator. It shows the customers with their accounts, transactions and arrangements, the notices to the data recipients, the registrations and the software products' participant statuses. ([Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])
- <a id="dh-1401"></a>**DH-1401** The operator console is a lab-only feature, and a real component does not depend on it. ([Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])
- <a id="dh-1402"></a>**DH-1402** The operator console is not a consumer dashboard and does not meet rule 1.15, because the consumer dashboard is an online service for the consumer. The [consumer dashboard](consumer-dashboard.md#dh-1900) is on the online bank site. ([CDR Rules][cdr-rules], rule 1.15(1))

## Overview

- <a id="dh-1403"></a>**DH-1403** The overview is the console's first page, at the path `/`. ([Judgement: an overview of counts and newest changes, with no personal information](#dh-1500))
- <a id="dh-1404"></a>**DH-1404** The overview shows these counts. ([Judgement: an overview of counts and newest changes, with no personal information](#dh-1500))
  - the customers
  - the open accounts and the closed accounts
  - the current arrangements and the ended arrangements
  - the registrations
  - the registered software products whose participant status is not `ACTIVE`
- <a id="dh-1405"></a>**DH-1405** Each overview count links to its list, when the console has one. The customer count, for example, links to the customer list. ([Judgement: an overview of counts and newest changes, with no personal information](#dh-1500))
- <a id="dh-1406"></a>**DH-1406** The overview shows the 10 newest changes, newest first. ([Judgement: an overview of counts and newest changes, with no personal information](#dh-1500))
- <a id="dh-1407"></a>**DH-1407** An overview change is one of these kinds. Transactions and notices are not overview changes. ([Judgement: no transactions or notices in the changes of the overview](#dh-1501))
  - creating a customer
  - creating an account and closing an account
  - confirming an arrangement and ending an arrangement
  - registering, changing and deleting a registration
- <a id="dh-1408"></a>**DH-1408** Each overview change shows its time and kind. ([Judgement: no transactions or notices in the changes of the overview](#dh-1501))
- <a id="dh-1409"></a>**DH-1409** A change to a customer, an account or an arrangement shows the customer number, which links to the customer's detail. ([Judgement: an overview of counts and newest changes, with no personal information](#dh-1500))
- <a id="dh-1410"></a>**DH-1410** A change to an arrangement or a registration shows the registration's `client_name`, which links to the registration when it exists. ([Judgement: an arrangement links only to the registration with its client ID](#dh-1508))
- <a id="dh-1411"></a>**DH-1411** When a change's kind has a detail, the change shows it. ([Judgement: no transactions or notices in the changes of the overview](#dh-1501))
  - the product name, for an account
  - the end of the sharing, for confirming an arrangement
  - the reason for the end, for ending an arrangement, and the [method of a withdrawal](end-of-an-arrangement.md#dh-0917)
- <a id="dh-1412"></a>**DH-1412** The overview does not show a customer's name or email address, an account's display name or an account number. ([Judgement: an overview of counts and newest changes, with no personal information](#dh-1500))

## Customers and accounts

- <a id="dh-1413"></a>**DH-1413** The customer list shows, for each customer, the customer number, name, email address, number of open accounts and number of arrangements that have not ended. ([Judgement: a search of the customers by customer number, name or email address](#dh-1503))
- <a id="dh-1414"></a>**DH-1414** An arrangement that has not ended has no event that ended it, and its sharing ends after the request time. For example, an arrangement whose sharing ended one minute ago with no event is not counted. ([the end of an arrangement](end-of-an-arrangement.md#dh-0900); [Judgement: the count ends an arrangement at the end of its sharing](#dh-1502))
- <a id="dh-1415"></a>**DH-1415** The lab operator can search the customer list by part of the customer number, name or email address. "Smi" finds the customer "Jane Smith", for example. ([CDR Rules][cdr-rules], rule 9.5; [Judgement: a search of the customers by customer number, name or email address](#dh-1503))
- <a id="dh-1416"></a>**DH-1416** A customer's detail shows the customer number, first name, last name, email address and time of the last change. ([CDR Rules][cdr-rules], rule 9.5; [Judgement: a search of the customers by customer number, name or email address](#dh-1503))
- <a id="dh-1417"></a>**DH-1417** A customer's detail shows each of the customer's accounts and arrangements. ([CDR Rules][cdr-rules], rule 9.5; [Judgement: a search of the customers by customer number, name or email address](#dh-1503))
- <a id="dh-1418"></a>**DH-1418** A customer's detail shows these fields for each account. ([the fields of an account](operator-interface.md#dh-0722); [Judgement: no mask of the account number for the lab operator](operator-interface.md#dh-0774))
  - the display name, product category and product name
  - the BSB and the full account number
  - the credit limit, current balance and available balance
  - the status and creation date
- <a id="dh-1419"></a>**DH-1419** An account's creation date is its `creationDate`, the date in UTC. ([CDS: BankingAccountV3][cds-schema-account]; [Judgement: the date of creation is the `creationDate` of the banking APIs](#dh-1504))
- <a id="dh-1420"></a>**DH-1420** An account's transactions appear newest first, with the fields that the [operator interface](operator-interface.md#dh-0724) defines. ([Judgement: five columns and one details column for the transactions](#dh-1506))
- <a id="dh-1421"></a>**DH-1421** An account's transactions include every transaction of the account, with no time limit. ([Judgement: all the transactions for the lab operator, with no 2-year limit](#dh-1505))
- <a id="dh-1422"></a>**DH-1422** A transaction's time, description, type, status and amount are columns, and a details column shows every other field that has a value. ([Judgement: five columns and one details column for the transactions](#dh-1506))
- <a id="dh-1423"></a>**DH-1423** Each list row links to the detail of its record. A row in the customer list, for example, links to the customer's detail. ([Judgement: a search of the customers by customer number, name or email address](#dh-1503))

## Arrangements

- <a id="dh-1424"></a>**DH-1424** A customer's detail shows these fields for each arrangement. ([CDR Rules][cdr-rules], rule 9.3(1)(a) to (c))
  - the `cdr_arrangement_id`
  - the software product's ID and `clientName`
  - the scopes and the accounts
  - the confirmation time and the end of the sharing
  - for an arrangement that an event ended: the time and reason of the end
  - for a withdrawal: the [method of the withdrawal](end-of-an-arrangement.md#dh-0917)
- <a id="dh-1425"></a>**DH-1425** When an arrangement has no account, its accounts show as "None". An arrangement with no `bank:` scope, for example, has no account selection. ([the account selection on the authorisation page](authorisation.md#dh-0819))
- <a id="dh-1426"></a>**DH-1426** For an arrangement with a notice, the detail shows the notice's status and each attempt with its time and result. ([CDR Rules][cdr-rules], rule 4.26A and rule 9.3(1); [the record of a notice](end-of-an-arrangement.md#dh-0939); [the record of an attempt](end-of-an-arrangement.md#dh-0940))
- <a id="dh-1427"></a>**DH-1427** When a registration has an arrangement's client ID, the arrangement links to that registration. Otherwise it has no link. ([Judgement: an arrangement links only to the registration with its client ID](#dh-1508))

## Registrations

- <a id="dh-1428"></a>**DH-1428** The registration list shows these values for each registration. ([Judgement: counts of the arrangements that did not end and of all arrangements](#dh-1509))
  - the client ID, the software product ID and the `client_name`
  - the registration time and the time of the last change
  - the software product's participant status
  - the number of the client's arrangements that have not ended, and the total number of the client's arrangements
- <a id="dh-1429"></a>**DH-1429** The registration time is the time of the software product's last registration. ([Judgement: the times of a registration come from its events](#dh-1510))
- <a id="dh-1430"></a>**DH-1430** The time of the last change is the time of the registration's last `PUT`, or the registration time before any `PUT`. ([Judgement: the times of a registration come from its events](#dh-1510))
- <a id="dh-1431"></a>**DH-1431** A registration's detail shows its metadata, including each redirect URI, the `recipient_base_uri`, the `jwks_uri` and the scopes. ([CDS: Dynamic Client Registration][cds-dcr-endpoints])
- <a id="dh-1432"></a>**DH-1432** The console shows each registration URI as text with a copy button, not as a link, and loads no file from the URI. ([OWASP ASVS 5.0, V3.6.1][asvs-v3])
- <a id="dh-1433"></a>**DH-1433** A registration's detail shows each arrangement of its client ID, even an arrangement that has ended, in a paged table, newest first. ([Judgement: the arrangements of a registration in a table with pages, newest first](#dh-1511))
- <a id="dh-1434"></a>**DH-1434** Each row of a registration's arrangements shows the `cdr_arrangement_id`, the customer's name and customer number, the status, the confirmation time and the end of the sharing, and no email address. ([Judgement: the name and the customer number of the customer, with no email address](#dh-1512))
- <a id="dh-1435"></a>**DH-1435** The customer's name in a registration's arrangements links to the customer's detail. ([Judgement: the name and the customer number of the customer, with no email address](#dh-1512))

## Participant statuses

- <a id="dh-1436"></a>**DH-1436** The participant statuses page lists each software product that the data holder has a status for, with its name and status. ([CDS: Metadata Cache Management][cds-metadata-cache]; [the statuses from the Register](registration-management.md#dh-0679))
- <a id="dh-1437"></a>**DH-1437** A software product's name is its registration's `client_name`. A software product with no registration shows "Not registered". ([Judgement: the `client_name` of the registration is the name of a software product](#dh-1513))
- <a id="dh-1438"></a>**DH-1438** The page shows the time of the last Get Software Products Statuses response. A response with no change (304) also sets the time, and a failed request does not change it. ([CDS: Metadata Cache Management][cds-metadata-cache]; [Judgement: a 304 response also sets the time of the last Register response](#dh-1514))
- <a id="dh-1439"></a>**DH-1439** Until the data holder has fetched the statuses once, the page shows no time. ([Judgement: a 304 response also sets the time of the last Register response](#dh-1514))
- <a id="dh-1440"></a>**DH-1440** The lab operator can filter the list by registration: all, registered or not registered. ([Judgement: the `client_name` of the registration is the name of a software product](#dh-1513))

## Views that are not in the console

- <a id="dh-1441"></a>**DH-1441** The console does not show one-time passwords, signing keys, tokens or authorisation codes. ([Judgement: no one-time passwords, keys, tokens, products or event history in the console](#dh-1515))
- <a id="dh-1442"></a>**DH-1442** The console has no product view and no event history. ([Judgement: no one-time passwords, keys, tokens, products or event history in the console](#dh-1515))

## Presentation

The [web platform package](../../../web/packages/web-platform/DESIGN.md) sets the rules for a list's URL: [the filter, the search, the sort and the page of a list are in the URL](../../../web/packages/web-platform/DESIGN.md#wcon-0001).

- <a id="dh-1465"></a>**DH-1465** The console is for desktop browsers, with the design system's minimum console width. ([the minimum width of a console](../../../web/packages/ui/design/layout.md#ui-0070); [Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])
- <a id="dh-1466"></a>**DH-1466** The console header shows the brand's logo on the brand colour and the label "Operator console". The logo's text alternative is the brand name. ([WCAG 2.2, SC 1.1.1][wcag-1-1-1]; [Judgement: the brand on the shell, and the lab brand for the rest](#dh-1523))
- <a id="dh-1467"></a>**DH-1467** The console reads the brand name from the console API. Until the response arrives, and when the request fails, the header and the tab title say "Data holder". ([one source of the brand name](brand.md#dh-0305); [Judgement: the brand name from the console API, or "Data holder"](#dh-1524))
- <a id="dh-1468"></a>**DH-1468** The console uses the design system's console shell, with the brand roles that a participant console uses. ([the brand roles in a participant console](../../../web/packages/ui/design/tokens-and-brands.md#ui-0035); [Judgement: the brand on the shell, and the lab brand for the rest](#dh-1523))
- <a id="dh-1469"></a>**DH-1469** The rest of the console uses the lab brand, with its fonts, radius and compact density. ([the lab brand for the other roles](../../../web/packages/ui/design/tokens-and-brands.md#ui-0034); [the lab brand's fonts and radius](../../../web/packages/ui/design/tokens-and-brands.md#ui-0036); [the compact density of a console](../../../web/packages/ui/design/tokens-and-brands.md#ui-0028); [Judgement: the brand on the shell, and the lab brand for the rest](#dh-1523))
- <a id="dh-1470"></a>**DH-1470** The side navigation is not white for any preset brand. With the logo hidden, the shell colours distinguish each preset brand's console from every other preset brand's console and from the Register console. ([Judgement: a shell colour that is not white for each preset brand](#dh-1525))
- <a id="dh-1471"></a>**DH-1471** "Overview" is the first item in the side navigation. ([Judgement: an overview of counts and newest changes, with no personal information](#dh-1500))
- <a id="dh-1472"></a>**DH-1472** The browser tab's title is the brand name, and its icon is [the brand's mark](../../../pkg/platform/branddir/DESIGN.md#brand-0004). ([Judgement: the brand on the shell, and the lab brand for the rest](#dh-1523))
- <a id="dh-1474"></a>**DH-1474** A search replaces the list's history entry, while a sort or a page adds one. ([Judgement: the same action and form rules in each console](operator-console-create.md#dh-1517))
- <a id="dh-1475"></a>**DH-1475** A customer's detail, an account's transactions and a registration's detail each have their own URL. The page of a registration's arrangements is part of the registration detail's URL. ([Judgement: the same action and form rules in each console](operator-console-create.md#dh-1517))
- <a id="dh-1476"></a>**DH-1476** The console shows each time in the browser's time zone, as the design system specifies. ([Judgement: UTC for all times (ADR 0012)][adr-0012]; [the time zone and offset of a time](../../../web/packages/ui/design/content.md#ui-0147))
- <a id="dh-1477"></a>**DH-1477** An amount appears in the design system's format, and a pending transaction shows as pending. ([the format of an amount](../../../web/packages/ui/design/content.md#ui-0157); [no accounting format in a console](../../../web/packages/ui/design/content.md#ui-0159); [CDS: BankingTransactionDetailV3][cds-schema-transaction-detail])
- <a id="dh-1478"></a>**DH-1478** A BSB appears as two groups of three digits with a hyphen, for example `062-000`. Its copy button copies the 6 digits. ([Judgement: a BSB in two groups of three digits, and a copy of 6 digits](#dh-1526))
- <a id="dh-1479"></a>**DH-1479** The console meets the accessibility level for an operator console. ([the accessibility level of an operator console](../../../web/packages/ui/design/accessibility.md#ui-0111))

## Listener and security

The console is a web UI. The [web UI library](../../../pkg/platform/consolehttp/DESIGN.md) sets the rules for its `Host` allowlist, browser security, cache headers and routes.

- <a id="dh-2627"></a>**DH-2627** The console is on [the internal listener](deployment.md#dh-2623), alongside the operator interface. ([the web UI and its API on one listener](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0001); [Judgement: web UIs that the service embeds (ADR 0014)][adr-0014]; [Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="dh-1481"></a>**DH-1481** The setting `CONSOLE_ENABLED` [turns the console on, and the console is off by default](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0002). ([Judgement: the web UI is off by default](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0018))
- <a id="dh-1482"></a>**DH-1482** [The console's `Host` allowlist](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0004) is [the setting `INTERNAL_ALLOWED_HOSTS`](deployment.md#dh-2624), matched [regardless of case](../../../pkg/platform/hostallowlist/DESIGN.md#host-0002), for example `127.0.0.1:8180`. ([Judgement: a Host allowlist with no default](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0019))
- <a id="dh-1483"></a>**DH-1483** The console uses plain HTTP. ([Judgement: plain HTTP for the console](#dh-1527))
- <a id="dh-1484"></a>**DH-1484** The console has no sign-in, and the browser receives no credential. ([Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])
- <a id="dh-1485"></a>**DH-1485** The console serves the logo at `/brand/logo.svg`, the mark at `/brand/mark.svg` and a stylesheet at `/brand/console.css`, all under the console's [`Host` allowlist](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0004) and [response headers](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0007). ([Judgement: the console serves its own copy of the brand files](#dh-1528))
- <a id="dh-1486"></a>**DH-1486** The console's stylesheet sets only the brand roles that the console uses. ([Judgement: the console serves its own copy of the brand files](#dh-1528))
- <a id="dh-1487"></a>**DH-1487** The data holder serves the console only in the process that runs the APIs. A process that runs only the workers needs no console setting. ([a process needs only the settings that it uses](non-functional-requirements.md#dh-0010))

## Non-functional requirements

- <a id="dh-1488"></a>**DH-1488** Telemetry: the console API produces the same server telemetry as the data holder's other routes, and [the data holder's telemetry rules](non-functional-requirements.md#dh-0008) apply to it. ([Judgement: telemetry with OpenTelemetry (ADR 0006)][adr-0006])
- <a id="dh-1489"></a>**DH-1489** Telemetry: no console log contains a request's query string, and [no span contains it](../../../pkg/platform/telemetry/DESIGN.md#tele-0007). A search for a customer name, for example, puts no name in telemetry. ([no personal information in telemetry](non-functional-requirements.md#dh-0008); [Judgement: a search of the customers by customer number, name or email address](#dh-1503))
- <a id="dh-1490"></a>**DH-1490** Telemetry: the UI sends no telemetry. ([Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])
- <a id="dh-1491"></a>**DH-1491** Performance: a customer search returns one page of 25 customers and the total number of matches, and the data holder reads only that page from the database. A search that matches 1,000 customers, for example, returns 25 customers and the total 1,000. ([Judgement: one page from the database, as for the Register console](#dh-1529))
- <a id="dh-1492"></a>**DH-1492** Performance: a request for an account's transactions returns one page of 25 transactions and the total number of transactions, and the data holder reads only that page from the database. The first page of 10,000 transactions, for example, holds 25 transactions and reports the total 10,000. ([Judgement: one page from the database, as for the Register console](#dh-1529))

## Judgements

### <a id="dh-1500"></a>DH-1500 An overview of counts and newest changes, with no personal information

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC has a rule for a lab operator tool.
- Reason: A screenshot of the overview shows no personal information. The customer number is the identifier that the lab operator needs to find the customer, and it identifies a person only for someone with access to the console. A display name is text that a consumer can choose.

### <a id="dh-1501"></a>DH-1501 No transactions or notices in the changes of the overview

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC has a rule for a lab operator tool.
- Reason: A lab can have thousands of transactions, which would push out all other changes. An account's transactions and an arrangement's notice appear on their own pages.

### <a id="dh-1502"></a>DH-1502 The count ends an arrangement at the end of its sharing

- Kind: choice
- Basis: Step 3.3. An arrangement ends at the end of its sharing even with no event ([the end of an arrangement](end-of-an-arrangement.md#dh-0900)).
- Reason: The count follows the same rule as the end.

### <a id="dh-1503"></a>DH-1503 A search of the customers by customer number, name or email address

- Kind: choice
- Basis: Step 3.1. A consumer can ask the data holder for copies of their records "in any form" ([CDR Rules][cdr-rules], rule 9.5; [CDR Support: Rule 9.5 – Requests from CDR consumers for copies of records][support-copies-of-records]).
- Reason: The lab operator can then find one customer's records by a value that the consumer supplies: the customer number, name or email address. The query string of a search therefore contains personal information, so telemetry does not record it.

### <a id="dh-1504"></a>DH-1504 The date of creation is the `creationDate` of the banking APIs

- Kind: choice
- Basis: Step 3.3. The banking APIs return the `creationDate` as a date ([CDS: BankingAccountV3][cds-schema-account]).
- Reason: The lab operator sees the value that the data recipient receives.

### <a id="dh-1505"></a>DH-1505 All the transactions for the lab operator, with no 2-year limit

- Kind: choice
- Basis: Step 3.3. The banking APIs return only 2 years of transactions to a data recipient ([CDR Rules][cdr-rules], Schedule 3, clause 3.2(6)(a)).
- Reason: The 2-year limit applies to the data recipient. The lab operator acts for the brand, and the brand holds all of the customer's records.

### <a id="dh-1506"></a>DH-1506 Five columns and one details column for the transactions

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC has a rule for a lab operator tool.
- Reason: The table stays readable at 1280 CSS px and still shows every field that the operator interface defines.

### <a id="dh-1508"></a>DH-1508 An arrangement links only to the registration with its client ID

- Kind: choice
- Basis: Step 3.3. A software product that registers again after a `DELETE` gets a different client ID ([no client ID again](registration.md#dh-0634)).
- Reason: The registration with the arrangement's client ID is the one that the arrangement uses. A link to a new registration would show values that the arrangement did not use.

### <a id="dh-1509"></a>DH-1509 Counts of the arrangements that did not end and of all arrangements

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC has a rule for a lab operator tool.
- Reason: The arrangements that have not ended are the software product's current use. The total shows that a client had arrangements that have since ended.

### <a id="dh-1510"></a>DH-1510 The times of a registration come from its events

- Kind: choice
- Basis: Step 3.3. The registration metadata has no registration time ([CDS: Dynamic Client Registration][cds-dcr-endpoints]).
- Reason: The registration's events supply the times. A registration after a `DELETE` has a new client ID, so it is a new registration with its own time.

### <a id="dh-1511"></a>DH-1511 The arrangements of a registration in a table with pages, newest first

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC has a rule for a lab operator tool.
- Reason: A software product can have many arrangements, and one card per arrangement does not scale. The lab operator looks for the newest use of a software product first.

### <a id="dh-1512"></a>DH-1512 The name and the customer number of the customer, with no email address

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC has a rule for a lab operator tool.
- Reason: The name lets the lab operator find the consumer, and the customer number is the link's identifier. The customer's detail shows the email address, and one more column would make the table wider than 1280 CSS px.

### <a id="dh-1513"></a>DH-1513 The `client_name` of the registration is the name of a software product

- Kind: choice
- Basis: Step 3.3. The registration metadata defines `client_name` as the software product's name ([CDS: Dynamic Client Registration][cds-dcr-endpoints]), and the data holder has one registration per software product.
- Reason: The data holder does not read participant data from the Register, and Get Data Recipients would add a second Register client only for the names.

### <a id="dh-1514"></a>DH-1514 A 304 response also sets the time of the last Register response

- Kind: choice
- Basis: Step 3.3. A 304 response tells the data holder that its statuses are current ([CDS: Metadata Cache Management][cds-metadata-cache]).
- Reason: The lab operator sees that the data holder is still fetching the statuses. An old time shows that the data holder cannot fetch them.

### <a id="dh-1515"></a>DH-1515 No one-time passwords, keys, tokens, products or event history in the console

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC has a rule for a lab operator tool.
- Reason: A one-time password would let the lab operator authenticate as the consumer, and the mail sink and the telemetry backend have their own UIs. Get Products returns the products, and the data holder has one signing key. Only arrangements and registrations have events, and an arrangement's detail shows its end and its notice.

### <a id="dh-1523"></a>DH-1523 The brand on the shell, and the lab brand for the rest

- Kind: choice
- Basis: Step 3.3. The design system defines the brand roles in a participant console ([the brand roles in a participant console](../../../web/packages/ui/design/tokens-and-brands.md#ui-0035)).
- Reason: The console shows the brand and stays a dense tool for the lab operator. A different font would change the width of every table column. The label "Operator console" stops the lab operator from mistaking the console for a consumer page.

### <a id="dh-1524"></a>DH-1524 The brand name from the console API, or "Data holder"

- Kind: choice
- Basis: Step 3.3. The console API is the UI's only data source ([ADR 0014][adr-0014]).
- Reason: Changing the HTML page at runtime would add a second contract. "Data holder" is true for every brand.

### <a id="dh-1525"></a>DH-1525 A shell colour that is not white for each preset brand

- Kind: choice
- Basis: Step 3.3. The brand colour is white for three preset brands, so the side navigation uses the hero colour ([the side navigation on the hero colour](../../../web/packages/ui/design/layout.md#ui-0076)).
- Reason: A lab operator with more than one console open can find a brand's tab at a glance.

### <a id="dh-1526"></a>DH-1526 A BSB in two groups of three digits, and a copy of 6 digits

- Kind: choice
- Basis: Step 3.3. The CDS defines a BSB as 6 digits ([CDS: BankingAccountV3][cds-schema-account]).
- Reason: The two groups are the usual BSB format. The create form, the operator interface and the banking APIs use the 6 digits, so the copied value is one that each of them accepts.

### <a id="dh-1527"></a>DH-1527 Plain HTTP for the console

- Kind: choice
- Basis: Step 3.3. All lab ports bind to `127.0.0.1`, and the console sets no cookie ([ADR 0014][adr-0014]).
- Reason: The operator interface is also plain HTTP. With no cookie, the console needs no `Secure` attribute.

### <a id="dh-1528"></a>DH-1528 The console serves its own copy of the brand files

- Kind: choice
- Basis: Step 3.3. The console's Content Security Policy permits images and styles from the same origin only ([a strict CSP](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0020)).
- Reason: The public listener's brand files are on a different origin. The console serves the same files at the same paths, and uses a different name for a stylesheet with different content.

### <a id="dh-1529"></a>DH-1529 One page from the database, as for the Register console

- Kind: choice
- Basis: Step 3.3. The CDS performance requirements apply to the CDR APIs, not to a lab operator tool. The Register console follows the same rule ([Judgement: a list or a history reads one page from the database](../../register/design/operator-console.md#reg-1095)).
- Reason: The rule catches a page that loads all records at once, without needing a time limit, which would fail on a slow shared runner.

[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[support-copies-of-records]: https://cdr-support.zendesk.com/hc/en-us/articles/900004438886
[cds-schema-account]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingaccountv3
[cds-schema-transaction-detail]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-banking-api_schemas_tocSbankingtransactiondetailv3
[cds-dcr-endpoints]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#dynamic-client-registration-endpoints
[cds-metadata-cache]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#metadata-cache-management
[adr-0006]: ../../../docs/adr/0006-telemetry.md
[adr-0012]: ../../../docs/adr/0012-utc-for-all-times.md
[adr-0014]: ../../../docs/adr/0014-web-uis-as-embedded-react-single-page-applications.md
[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[asvs-v3]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x12-V3-Web-Frontend-Security.md
[wcag-1-1-1]: https://www.w3.org/TR/WCAG22/#non-text-content
