# Mock CDR Register: Operator console

This area describes the Register's lab-only operator console: its views, a participant's history, its presentation, its listener and security, and its non-functional requirements. The console's [actions](operator-console-actions.md) and [forms](operator-console-forms.md) are separate areas. The [console API](operator-console-api.md) supplies the data for the views.

## Scope

- <a id="reg-1000"></a>**REG-1000** The operator console is a web UI for the lab operator. It shows the participants, their statuses, the signing keys and the CDR certificates. ([Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])
- <a id="reg-1001"></a>**REG-1001** The operator console is a lab-only feature. A real component does not depend on it. ([Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])

## Lists

- <a id="reg-1002"></a>**REG-1002** The data recipient list shows, for each legal entity, the name, accreditation number, status, number of brands and number of software products. ([Judgement: the counts in the data recipient list include each status](operator-console-api.md#reg-1175))
- <a id="reg-1003"></a>**REG-1003** The lab operator can filter the data recipient list by status and search it by legal entity name. ([Judgement: a search finds a part of the name, with no pattern syntax](operator-console-api.md#reg-1173))
- <a id="reg-1004"></a>**REG-1004** The data holder list shows, for each legal entity, the name, legal entity ID, status, number of brands and the industries of its brands. ([Judgement: one row for each data holder, with the number of its brands](operator-console-api.md#reg-1177))
- <a id="reg-1005"></a>**REG-1005** The lab operator can filter the data holder list by status and search it by the legal entity's name or a brand's name, so a search for a brand name finds its data holder. ([Judgement: the data holder search also finds a brand name](operator-console-api.md#reg-1176))
- <a id="reg-1006"></a>**REG-1006** Each row of a list links to the detail of its record. For example, a row in the data recipient list links to that data recipient's detail. ([Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])

## Details

- <a id="reg-1007"></a>**REG-1007** The detail of a data recipient shows the legal entity's ID, name, accreditation number, accreditation level, logo URI, status and time of the last change. ([the accreditation of a data recipient legal entity](participants.md#reg-0211))
- <a id="reg-1008"></a>**REG-1008** The detail of a data recipient shows each brand with its ID, name, logo URI and status. ([the data recipient brand](participants.md#reg-0203))
- <a id="reg-1009"></a>**REG-1009** The detail of a data recipient shows each software product with its ID, status, metadata and the thumbprints of its registered client certificates. ([the metadata of a software product](participants.md#reg-0212); [the client certificates of a software product](participants.md#reg-0213))
- <a id="reg-1010"></a>**REG-1010** The detail of a data holder shows the legal entity's ID, name, logo URI, status and time of the last change. ([the data holder legal entity](participants.md#reg-0200))
- <a id="reg-1011"></a>**REG-1011** The detail of a data holder shows each brand with its brand ID, interim ID or both, name, brand group, logo URI, status, industries, endpoints and JWKS endpoint. ([the endpoints of a data holder brand](participants.md#reg-0207); [the identifiers of a data holder brand](participants.md#reg-0208))
- <a id="reg-1012"></a>**REG-1012** The detail of a data holder brand does not show its server certificates, but the history shows each server certificate issue with its thumbprint. ([the event of a server certificate issue](certificate-management.md#reg-0630); [Judgement: no server certificates in the detail of a data holder brand](#reg-1080))
- <a id="reg-1013"></a>**REG-1013** The detail of a participant links to its history. ([Judgement: the detail and the history on two pages](#reg-1091))
- <a id="reg-1412"></a>**REG-1412** The status actions and "Register certificate" are buttons after their record's details and before its child records. For example, a brand's buttons come before its software products. ([the action row of a record](../../../web/packages/ui/design/components.md#ui-0246))
- <a id="reg-1413"></a>**REG-1413** Each brand and each software product is a card that starts collapsed. The card's title bar shows its record's status. ([the cards that start collapsed](../../../web/packages/ui/design/components.md#ui-0241); [the title bar of a collapsible card](../../../web/packages/ui/design/components.md#ui-0239))
- <a id="reg-1414"></a>**REG-1414** The "Brands" heading and each "Software products" heading have "Show all" and "Hide all". ([Show all and Hide all](../../../web/packages/ui/design/components.md#ui-0244))

## History

- <a id="reg-1014"></a>**REG-1014** A participant's history lists each event in its legal entity's stream, newest first. ([Judgement: event sourcing (ADR 0003)][adr-0003])
- <a id="reg-1015"></a>**REG-1015** Each history entry shows the time, the event type, the event type's text and only the fields that the table in this group lists for that event type. The detail shows the current values of the other fields. ([Judgement: only the fields of the table in the history](operator-console-api.md#reg-1184))
- <a id="reg-1016"></a>**REG-1016** The history shows each event as one entry, in stream version order, and does not group the events of one action. For example, a suspension and each software product that it makes INACTIVE are separate entries. ([Judgement: one entry for each event](#reg-1081))
- <a id="reg-1017"></a>**REG-1017** A software product's name in the history is its name at the time of the event. For example, after a rename, an earlier entry shows the earlier name. ([Judgement: the name at the time of the event](#reg-1082))
- <a id="reg-1018"></a>**REG-1018** Each event type of a participant has one row in this group's table. ([Judgement: one business fact in each event type (ADR 0021)][adr-0021])

The table lists the text and the fields of each event type in the history.

| ID | Event type | Text in the history | Fields | Source |
|---|---|---|---|---|
| <a id="reg-1019"></a>**REG-1019** | `DataRecipientImported`, `DataHolderImported` | Loaded into the Register | None | [Judgement: a create and a load are different event types](#reg-1083) |
| <a id="reg-1020"></a>**REG-1020** | `DataRecipientCreated`, `DataHolderCreated` | Created by the operator | None | [Judgement: a create and a load are different event types](#reg-1083) |
| <a id="reg-1021"></a>**REG-1021** | `DataRecipientDetailsChanged`, `DataHolderDetailsChanged` | Legal entity details changed | None | [Judgement: one business fact in each event type (ADR 0021)][adr-0021] |
| <a id="reg-1022"></a>**REG-1022** | `DataHolderLegalEntityRemoved` | Data holder removed | None | [Judgement: one business fact in each event type (ADR 0021)][adr-0021] |
| <a id="reg-1023"></a>**REG-1023** | `DataRecipientBrandAdded`, `DataHolderBrandAdded` | Brand added | Brand ID and name | [Judgement: the history gives a brand as `brandId` and `brandName`](operator-console-api.md#reg-1186) |
| <a id="reg-1024"></a>**REG-1024** | `DataRecipientBrandDetailsChanged`, `DataHolderBrandDetailsChanged` | Brand details changed | Brand ID and name | [Judgement: the history gives a brand as `brandId` and `brandName`](operator-console-api.md#reg-1186) |
| <a id="reg-1025"></a>**REG-1025** | `DataRecipientBrandActivated`, `DataHolderBrandActivated` | Brand activated | Brand ID and name | [Judgement: the history gives a brand as `brandId` and `brandName`](operator-console-api.md#reg-1186) |
| <a id="reg-1026"></a>**REG-1026** | `DataRecipientBrandDeactivated`, `DataHolderBrandDeactivated` | Brand deactivated | Brand ID and name | [Judgement: the history gives a brand as `brandId` and `brandName`](operator-console-api.md#reg-1186) |
| <a id="reg-1027"></a>**REG-1027** | `DataRecipientBrandRemoved`, `DataHolderBrandRemoved` | Brand removed | Brand ID and name | [Judgement: the history gives a brand as `brandId` and `brandName`](operator-console-api.md#reg-1186) |
| <a id="reg-1028"></a>**REG-1028** | `SoftwareProductAdded` | Software product added | Software product ID and name | [Judgement: the name at the time of the event](#reg-1082) |
| <a id="reg-1029"></a>**REG-1029** | `SoftwareProductDetailsChanged` | Software product details changed | Software product ID and name | [Judgement: the name at the time of the event](#reg-1082) |
| <a id="reg-1030"></a>**REG-1030** | `AccreditationSuspended` | Accreditation suspended | None | [CDS: Participant Statuses][cds-participant-statuses] |
| <a id="reg-1031"></a>**REG-1031** | `AccreditationRevoked` | Accreditation revoked | None | [CDS: Participant Statuses][cds-participant-statuses] |
| <a id="reg-1032"></a>**REG-1032** | `AccreditationSurrendered` | Accreditation surrendered | None | [CDS: Participant Statuses][cds-participant-statuses] |
| <a id="reg-1033"></a>**REG-1033** | `AccreditationReinstated` | Accreditation reinstated | None | [CDS: Participant Statuses][cds-participant-statuses] |
| <a id="reg-1034"></a>**REG-1034** | `SoftwareProductActivated` | Software product activated | Software product ID and name | [Judgement: the name at the time of the event](#reg-1082) |
| <a id="reg-1035"></a>**REG-1035** | `SoftwareProductDeactivated` | Software product deactivated | Software product ID and name | [Judgement: the name at the time of the event](#reg-1082) |
| <a id="reg-1036"></a>**REG-1036** | `SoftwareProductRemoved` | Software product removed | Software product ID and name | [Judgement: the name at the time of the event](#reg-1082) |
| <a id="reg-1037"></a>**REG-1037** | `ClientCertificateRegistered` | Client certificate registered | Software product ID and name, and the thumbprint | [Judgement: the name at the time of the event](#reg-1082) |
| <a id="reg-1038"></a>**REG-1038** | `ClientCertificateIssued` | Client certificate issued | Software product ID and name, and the thumbprint | [Judgement: the name at the time of the event](#reg-1082) |
| <a id="reg-1039"></a>**REG-1039** | `ClientCertificateRemoved` | Client certificate removed | Software product ID and name, and the thumbprint | [Judgement: the name at the time of the event](#reg-1082) |
| <a id="reg-1040"></a>**REG-1040** | `ServerCertificateIssued` | Server certificate issued | Brand ID and name, and the thumbprint | [Judgement: no server certificates in the detail of a data holder brand](#reg-1080) |

## Key sets

- <a id="reg-1041"></a>**REG-1041** The console shows the two key sets: the access token keys and the SSA keys. ([the two key sets](authorisation-server.md#reg-0465))
- <a id="reg-1042"></a>**REG-1042** Each key shows its key ID, state and the time at which the Register created it. ([Judgement: each key shows its creation time](#reg-1084))
- <a id="reg-1043"></a>**REG-1043** The state of a key is one of these. ([the two steps of a key change](authorisation-server.md#reg-0468))
  - the key that signs
  - the next key
  - the previous key, which the JWKS still publishes
- <a id="reg-1044"></a>**REG-1044** A key set's keys appear in this order: the key that signs, then the next key, then the previous key. ([Judgement: the signing key first, then the next and the previous key](#reg-1085))

## CDR certificates

- <a id="reg-1045"></a>**REG-1045** The CDR certificates page shows [the CDR CA bundle](certificate-management.md#reg-0616) in PEM. ([the CDR CA bundle for the lab operator](certificate-management.md#reg-0615); [Judgement: the Register is the CDR intermediate CA (ADR 0022)][adr-0022])
- <a id="reg-1046"></a>**REG-1046** The CDR certificates page lists the mock CDR intermediate's revocations, newest first. Each revocation shows the serial number, subject, thumbprint, time and reason. ([Judgement: the console lists each revocation with its subject and thumbprint](#reg-1086))
- <a id="reg-1047"></a>**REG-1047** The list of revocations includes the lab set-up certificates that the lab operator revokes. For example, a revocation of the conformance suite's client certificate appears in the list. ([a revocation of a certificate of the lab set-up](certificate-revocation.md#reg-0701); [Judgement: the console lists each revocation with its subject and thumbprint](#reg-1086))

## Presentation

The [web platform package](../../../web/packages/web-platform/DESIGN.md) defines the rules for a list's URL. For example, [the filter, the search, the sort and the page of a list are in the URL](../../../web/packages/web-platform/DESIGN.md#wcon-0001).

- <a id="reg-1048"></a>**REG-1048** The console is for desktop browsers, with the design system's minimum console width. ([the minimum width of a console](../../../web/packages/ui/design/layout.md#ui-0070); [Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])
- <a id="reg-1049"></a>**REG-1049** The console uses the design system's console shell, with the lab brand for each role and the compact density. ([the lab brand for each role that a participant brand does not give](../../../web/packages/ui/design/tokens-and-brands.md#ui-0034); [the compact density of a console](../../../web/packages/ui/design/tokens-and-brands.md#ui-0028))
- <a id="reg-1050"></a>**REG-1050** The side navigation marks each page's section as current, even when the page's URL is not under the section's URL. For example, each form of a data recipient, a brand or a software product marks "Data recipients". ([Judgement: a form marks the section of its record as current](#reg-1087))
- <a id="reg-1051"></a>**REG-1051** The header and the browser tab title show the name "CDR Register". ([Judgement: the name "CDR Register" in the header and the browser tab](#reg-1088))
- <a id="reg-1053"></a>**REG-1053** A list's search applies while the lab operator types, as the design system defines. ([when the search of the filter bar applies](../../../web/packages/ui/design/components.md#ui-0271))
- <a id="reg-1054"></a>**REG-1054** A search replaces the list's history entry, while a filter, a sort and a page add one. ([Judgement: a search replaces the history entry, and other list changes add one](#reg-1090))
- <a id="reg-1055"></a>**REG-1055** A participant's detail and history each have their own URL, and the history's page number is in the URL. ([Judgement: the detail and the history on two pages](#reg-1091))
- <a id="reg-1056"></a>**REG-1056** The CDR certificates page has its own URL, and the revocation list's page number is in the URL. ([Judgement: the state of a list is in the URL](../../../web/packages/web-platform/DESIGN.md#wcon-0020))
- <a id="reg-1057"></a>**REG-1057** The console shows each time in the browser's time zone, as the design system defines. ([the time zone and the offset of a time](../../../web/packages/ui/design/content.md#ui-0147); [Judgement: the time zone of the browser](#reg-1092))
- <a id="reg-1058"></a>**REG-1058** The console loads no image from a participant and shows a logo URI as text. ([OWASP ASVS 5.0, V3.6.1][asvs-v3]; [the Content Security Policy of the web UI](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0007))
- <a id="reg-1059"></a>**REG-1059** The console shows each participant URI as text with a copy button, not as a link. For example, a redirect URI has a copy button. ([Judgement: the URIs of a participant as text](#reg-1093))
- <a id="reg-1060"></a>**REG-1060** The console meets the accessibility level for an operator console. ([the accessibility level of an operator console](../../../web/packages/ui/design/accessibility.md#ui-0111))

## Listener and security

The console is a web UI. The [web UI library](../../../pkg/platform/consolehttp/DESIGN.md) defines the rules for its `Host` allowlist, browser security, cache headers and routes.

- <a id="reg-1507"></a>**REG-1507** The console is on [the internal listener](deployment.md#reg-1499), with the operator interface. ([the web UI and its API on one listener](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0001); [Judgement: web UIs that the service embeds (ADR 0014)][adr-0014]; [Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="reg-1062"></a>**REG-1062** The setting `CONSOLE_ENABLED` [turns the console on, and the console is off by default](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0002). ([Judgement: the web UI is off by default](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0018))
- <a id="reg-1063"></a>**REG-1063** [The console's `Host` allowlist](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0004) is [the setting `INTERNAL_ALLOWED_HOSTS`](deployment.md#reg-1501), for example `127.0.0.1:8080`, [compared without regard to case](../../../pkg/platform/hostallowlist/DESIGN.md#host-0002). ([Judgement: a Host allowlist with no default](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0019))
- <a id="reg-1064"></a>**REG-1064** The console uses plain HTTP. ([Judgement: plain HTTP for the console](#reg-1094))
- <a id="reg-1065"></a>**REG-1065** The console has no sign-in, and the browser receives no credential. ([Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])

## Non-functional requirements

- <a id="reg-1066"></a>**REG-1066** Telemetry: the console API has the same server telemetry as the Register's other routes, so each console API request has a server span. ([Judgement: telemetry with OpenTelemetry (ADR 0006)][adr-0006])
- <a id="reg-1067"></a>**REG-1067** Telemetry: the UI sends no telemetry. ([Judgement: web UIs that the service embeds (ADR 0014)][adr-0014])
- <a id="reg-1068"></a>**REG-1068** Performance: a list of data recipients or data holders returns one page of 25 records and the total number of records, and the Register reads only that page from the database. The first page of 1,000 data holders has 25 records and the total 1,000, for example. ([Judgement: a list or a history reads one page from the database](#reg-1095))
- <a id="reg-1069"></a>**REG-1069** Performance: a participant's history returns one page of 25 events and the total number of events, and the Register reads only that page from the database. The first page of a history of 1,000 events has 25 events and the total 1,000, for example. ([Judgement: a list or a history reads one page from the database](#reg-1095))

## Judgements

### <a id="reg-1080"></a>REG-1080 No server certificates in the detail of a data holder brand

- Kind: choice
- Basis: Step 3.3. [The Register does not register a server certificate](certificate-management.md#reg-0629), and no API of the Register uses it ([Judgement: a server certificate issue is an event, not a registration](certificate-management.md#reg-0651)).
- Reason: The issue event is the only record of a server certificate, and the history shows it with its thumbprint.

### <a id="reg-1081"></a>REG-1081 One entry for each event

- Kind: choice
- Basis: Step 3.3. The events have no field that names the action that caused them ([Judgement: one business fact in each event type (ADR 0021)][adr-0021]).
- Reason: A group would need a cause that the events lack. A suspension and its cascade have the same time, and the stream version gives their order.

### <a id="reg-1082"></a>REG-1082 The name at the time of the event

- Kind: choice
- Basis: Step 3.3. The events of a software product carry only its ID ([Judgement: one business fact in each event type (ADR 0021)][adr-0021]).
- Reason: A history shows the record as it was, so the name comes from the stream's state at that event.

### <a id="reg-1083"></a>REG-1083 A create and a load are different event types

- Kind: choice
- Basis: Step 3.3. An event type records one business fact ([Judgement: one business fact in each event type (ADR 0021)][adr-0021]).
- Reason: A create by the lab operator and a load are different facts, so the history shows whether the load or the lab operator made the record.

### <a id="reg-1084"></a>REG-1084 Each key shows its creation time

- Kind: choice
- Basis: Step 3.3. The CDS defines no time for a signing key in the JWKS ([the two key sets](authorisation-server.md#reg-0465)).
- Reason: The Register stores no other time for a key, and the creation time shows the order of a key change.

### <a id="reg-1085"></a>REG-1085 The signing key first, then the next and the previous key

- Kind: choice
- Basis: Step 3.3. The CDS defines no order of the keys ([the two key sets](authorisation-server.md#reg-0465)).
- Reason: The order matches the JWKS, and the lab operator looks first for the key that signs.

### <a id="reg-1086"></a>REG-1086 The console lists each revocation with its subject and thumbprint

- Kind: choice
- Basis: Step 3.3. The CRL lists the revocations only in DER ([the CRL in DER](certificate-revocation.md#reg-0718)). The Register receives the certificate in each revocation request ([the request body of a revocation](certificate-revocation.md#reg-0702)).
- Reason: The subject and the thumbprint let the lab operator compare a revocation with its confirmation and with a software product's registered thumbprints. The Register can store these values from the request.

### <a id="reg-1087"></a>REG-1087 A form marks the section of its record as current

- Kind: choice
- Basis: Step 3.3. The design system defines the side navigation, but not the section of a form ([the structure of a console](../../../web/packages/ui/design/layout.md#ui-0071)).
- Reason: The lab operator sees where they are in the console, and a form belongs to its record's section.

### <a id="reg-1088"></a>REG-1088 The name "CDR Register" in the header and the browser tab

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC sets a rule for a tool of the lab operator.
- Reason: The lab operator manages the Register. "Console" names the component, not what the lab operator sees.

### <a id="reg-1090"></a>REG-1090 A search replaces the history entry, and other list changes add one

- Kind: choice
- Basis: Step 3.3. The search applies while the lab operator types ([when the search of the filter bar applies](../../../web/packages/ui/design/components.md#ui-0271)).
- Reason: With a replaced entry, Back does not step through each pause in the typing, whereas a filter, a sort and a page are each a separate decision by the lab operator.

### <a id="reg-1091"></a>REG-1091 The detail and the history on two pages

- Kind: choice
- Basis: Step 3.3. Neither the CDS nor the ACCC sets a rule for a tool of the lab operator.
- Reason: The history has its own page in the URL, as a list does, so the lab operator can share a page of the history or return to it.

### <a id="reg-1092"></a>REG-1092 The time zone of the browser

- Kind: choice
- Basis: Step 3.3. [ADR 0012][adr-0012] permits a different time zone where a person sees the time.
- Reason: The lab operator compares a time in the console with their own clock, and the offset lets them compare it with a UTC time, for example in the logs.

### <a id="reg-1093"></a>REG-1093 The URIs of a participant as text

- Kind: choice
- Basis: Step 3.3. The UI loads no file from a different origin ([OWASP ASVS 5.0, V3.6.1][asvs-v3]).
- Reason: The URIs are for software, for example redirect URIs, API base URIs and JWKS URIs. The services' lab host names do not always resolve in the lab operator's browser, and the lab operator copies a URI into a different tool.

### <a id="reg-1094"></a>REG-1094 Plain HTTP for the console

- Kind: choice
- Basis: Step 3.3. All lab ports bind to `127.0.0.1`, and the console sets no cookie ([ADR 0014][adr-0014]). Browsers send `Sec-Fetch-Site` to `localhost` over HTTP ([Fetch Metadata][fetch-metadata]).
- Reason: The operator interface also uses plain HTTP. Without a cookie, the console needs no `Secure` attribute. [The cross-origin check](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0005) works over HTTP.

### <a id="reg-1095"></a>REG-1095 A list or a history reads one page from the database

- Kind: choice
- Basis: Step 3.3. The CDS performance requirements are for the data holder APIs, not for a tool of the lab operator ([CDS: Non-functional Requirements][cds-nfrs]).
- Reason: The seed data is small, so a page that loads all records is not slow in the lab. A rule for one page finds that fault without a time limit, and a time limit fails on a slow shared runner.

[adr-0003]: ../../../docs/adr/0003-event-sourcing.md
[adr-0006]: ../../../docs/adr/0006-telemetry.md
[adr-0012]: ../../../docs/adr/0012-utc-for-all-times.md
[adr-0014]: ../../../docs/adr/0014-web-uis-as-embedded-react-single-page-applications.md
[adr-0021]: ../../../docs/adr/0021-record-one-business-fact-in-each-event-type.md
[adr-0022]: ../../../docs/adr/0022-run-the-mock-cdr-intermediate-ca-in-the-register.md
[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[cds-participant-statuses]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#participant-statuses
[cds-nfrs]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#non-functional-requirements
[fetch-metadata]: https://w3c.github.io/webappsec-fetch-metadata/
[asvs-v3]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x12-V3-Web-Frontend-Security.md
