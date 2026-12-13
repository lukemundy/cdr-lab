# Mock data recipient: Consent

This area covers bank selection, the consent page, the redirection notice, the record of each consent, its withdrawal, the bank ending the collection and the end of a consent. A member gives two consents together: a collection consent and a use consent. The [authorisation](authorisation.md) at the bank follows the consent.

## Selection of a bank

- <a id="dr-0800"></a>**DR-0800** The home page has an action to connect a bank, which opens the bank selection page. ([Judgement: a landing page that says what the app does](web-app.md#dr-0252))
- <a id="dr-0801"></a>**DR-0801** The bank selection page lists [each bank that the web app offers](participation.md#dr-0719) in alphabetical order of brand name, each with its logo and brand name. ([CDS: Get Data Holder Brands][cds-get-dh-brands])
- <a id="dr-0839"></a>**DR-0839** On the bank selection page, each bank with a connection that [the home page shows](accounts-and-transactions.md#dr-1101) has the label "Connected". The member can still select that bank and connect it again. ([CDR Rules][cdr-rules], rule 1.8 and rule 4.12(2); [Judgement: a label for a connected bank, with no block](#dr-0858))
- <a id="dr-0802"></a>**DR-0802** When the member selects a bank, the web app shows the consent page for that bank. ([CDR Rules][cdr-rules], rule 4.11(1))
- <a id="dr-0803"></a>**DR-0803** Every page and API operation that connects a bank needs a session and the member details. ([the member details before every other page](sign-up.md#dr-0321))

## Content of the consent page

The consent page presents the information that [CDR Rules][cdr-rules], rule 4.11(3), requires for the brand's consents. The brand has no outsourced service provider, sponsor, fee, direct marketing or de-identification, so rule 4.11(3)(ca), (d), (da), (e), (f) and (i) require no information.

- <a id="dr-0804"></a>**DR-0804** The consent page shows the data recipient's brand name and the accreditation number from [the Register](participation.md#dr-0715). ([CDR Rules][cdr-rules], rule 4.11(3)(a) and (b))
- <a id="dr-0805"></a>**DR-0805** The consent page shows the selected bank's logo and brand name, and says that the brand asks to collect the data from that bank. ([CDR Rules][cdr-rules], rule 4.11(1)(a))
- <a id="dr-0806"></a>**DR-0806** For each data cluster in the table below, the consent page shows the CDS data cluster language and permission language, word for word. ([CDS: Data Language Standards][cds-data-language]; [the data language on the data holder's authorisation page](../../dataholder/design/authorisation.md#dh-0803))

| ID | Data cluster | Permissions | Scope | Selection | Source |
|---|---|---|---|---|---|
| <a id="dr-0807"></a>**DR-0807** | Account name, type and balance | Name of account; Type of account; Account balance | `bank:accounts.basic:read` | Required. The page has no control to remove it. | [CDS: Banking Language][cds-banking-language]; [Judgement: the account cluster is required and the transaction cluster is optional](#dr-0851) |
| <a id="dr-0808"></a>**DR-0808** | Transaction details | Incoming and outgoing transactions; Amounts; Dates; Descriptions of transactions; Who you have sent money to and received money from | `bank:transactions:read` | Optional. A checkbox that is not selected when the page opens. | [CDS: Banking Language][cds-banking-language]; [Judgement: the account cluster is required and the transaction cluster is optional](#dr-0851) |

- <a id="dr-0809"></a>**DR-0809** The consent page asks for no other data cluster. ([CDR Rules][cdr-rules], rule 1.8 and rule 4.12(2); [Judgement: the account cluster is required and the transaction cluster is optional](#dr-0851))
- <a id="dr-0810"></a>**DR-0810** The consent page states how the data is used: the brand shows the accounts, balances and transactions to the member in the web app. It states no other use. ([CDR Rules][cdr-rules], rule 4.11(1)(aa)(ii); [Judgement: a collection consent and a use consent on one page](#dr-0850))
- <a id="dr-0811"></a>**DR-0811** For each data cluster, the consent page says why the brand needs it, for example "We need your account names, types and balances to show your accounts". It also says that the brand uses the data only to show it to the member. ([CDR Rules][cdr-rules], rule 4.11(3)(c)(i) and (ii))
- <a id="dr-0812"></a>**DR-0812** The consent page says why the brand needs the sharing period that the member selects, and that the first collection fetches transactions from up to 90 days before the connection. ([CDR Rules][cdr-rules], rule 4.11(3)(c)(i); [the first collection's window](data-collection.md#dr-1011))
- <a id="dr-0813"></a>**DR-0813** The consent page says that the brand collects the data once a day, and again whenever the member asks for new data. ([CDR Rules][cdr-rules], rule 4.11(3)(c)(i); [the collection run schedule](data-collection.md#dr-1000))
- <a id="dr-0814"></a>**DR-0814** The consent page says that the member can withdraw the consent at any time, on the consumer dashboard or by email to the brand's contact address. ([CDR Rules][cdr-rules], rule 4.11(3)(g) and rule 4.13(1); [the withdrawal on the dashboard](consumer-dashboard.md#dr-1178); [Judgement: one contact address for the alternative method of withdrawal and the requests for records](consumer-dashboard.md#dr-1190))
- <a id="dr-0815"></a>**DR-0815** The consent page says that the brand deletes the data when it becomes redundant data, and that it does not de-identify the data. ([CDR Rules][cdr-rules], rule 4.11(3)(h)(i) and rule 4.17(1)(a); [Judgement: no election to delete, because the brand deletes all redundant data](#dr-0853))
- <a id="dr-0816"></a>**DR-0816** The consent page has no election to delete redundant data. ([CDR Rules][cdr-rules], rule 4.16(3); [Judgement: no election to delete, because the brand deletes all redundant data](#dr-0853))
- <a id="dr-0817"></a>**DR-0817** The consent page text is in plain language and meets the consumer UI accessibility target. ([CDS: Consent Standards][cds-cx-consent]; [plain language in a consumer UI](../../../web/packages/ui/design/content.md#ui-0142); [the accessibility target](web-app.md#dr-0218))

## Sharing period

- <a id="dr-0818"></a>**DR-0818** The consent page asks the member to select one sharing period from these values, with none selected when the page opens. ([CDR Rules][cdr-rules], rule 4.11(1)(b)(i) and rule 4.12(1); [Judgement: four sharing periods up to 12 months, with none selected](#dr-0852))
  - 1 month (30 days)
  - 3 months (90 days)
  - 6 months (180 days)
  - 12 months (365 days)
- <a id="dr-0819"></a>**DR-0819** When the member selects a sharing period, the consent page shows the date on which the consent expires. ([CDR Rules][cdr-rules], rule 4.11(1)(b); [a date in the browser's time zone](../../../web/packages/ui/design/content.md#ui-0147))
- <a id="dr-0820"></a>**DR-0820** The authorisation request's `sharing_duration` is the selected period in seconds, for example 31,536,000 seconds for 12 months. ([CDS: Requesting Sharing Duration][cds-sharing-duration])

## Express consent

- <a id="dr-0821"></a>**DR-0821** The consent page has one primary action, "I agree", and a control to cancel. No control is preselected for the member, except the required data cluster. ([CDR Rules][cdr-rules], rule 4.11(1)(c) and Note 1)
- <a id="dr-0822"></a>**DR-0822** When the member agrees with no sharing period selected, the page shows a field error on the sharing period, and the data recipient records no consent. ([CDR Rules][cdr-rules], rule 4.11(1)(b); [a problem's field errors](../../../pkg/platform/problem/DESIGN.md#prob-0003))
- <a id="dr-0823"></a>**DR-0823** When the member agrees, the data recipient records [the consent](#dr-0831). When the member cancels, it records nothing and the web app shows the home page. ([CDR Rules][cdr-rules], rule 9.3(2)(a))

## Redirection notice

- <a id="dr-0824"></a>**DR-0824** After the member agrees, the web app shows a redirection notice before the browser goes to the bank. ([CDS: Consent Standards][cds-cx-consent]; [Judgement: a redirection notice on its own page](#dr-0855))
- <a id="dr-0825"></a>**DR-0825** The redirection notice names the bank and says that the member confirms their identity at the bank with a one-time password, and that the bank does not ask for a password. ([CDS: Consent Standards][cds-cx-consent]; [CDS: Common Authentication Standards][cds-cx-authentication])
- <a id="dr-0826"></a>**DR-0826** The redirection notice has one primary action, "Continue to <bank brand name>", and a control to cancel. The action [starts the authorisation flow](authorisation.md#dr-0900). ([CDS: Consent Standards][cds-cx-consent]; [Judgement: a redirection notice on its own page](#dr-0855))

## Record of a consent

- <a id="dr-0827"></a>**DR-0827** The data recipient records each consent and its lifecycle as events, in one event stream per consent. ([Judgement: event-sourced state (ADR 0003)][adr-0003]; [Judgement: one stream for each consent, with one event for each collection run](#dr-0856))
- <a id="dr-0828"></a>**DR-0828** Each event type records one fact. ([Judgement: one business fact for each event type (ADR 0021)][adr-0021])
- <a id="dr-0829"></a>**DR-0829** An event contains only identifiers, times, codes, counts and the consent's choices. It contains no CDR data and no personal information other than the member ID, so it holds no name, email address, IP address, account ID, amount, description or token. ([CDR Rules][cdr-rules], rule 9.3; [Judgement: one stream for each consent, with one event for each collection run](#dr-0856))
- <a id="dr-0830"></a>**DR-0830** Each event carries the time when the data recipient recorded it. When the fact happened at a different time, the event also carries that time. ([CDR Rules][cdr-rules], rule 9.3(3))
- <a id="dr-0831"></a>**DR-0831** A consent's stream records these facts. ([CDR Rules][cdr-rules], rule 9.3(2)(a), (b), (c), (e), rule 9.3(3) and rule 1.18(b); [Judgement: a record of each notification in the stream of the consent](notifications.md#dr-1298); [Judgement: one business fact for each event type (ADR 0021)][adr-0021])
  - the member gave the consent: the consent ID, member ID, the bank's brand ID, the scopes, the sharing period and the consent text version
  - the bank granted the authorisation: the `cdr_arrangement_id` and the time at which the consent expires
  - the authorisation flow ended without authorisation: the error code
  - [a collection run succeeded](data-collection.md#dr-1015), or [a collection run failed](data-collection.md#dr-1016)
  - the consent expired
  - [the bank notified the end of the arrangement](#dr-1243): the data holder brand ID and the time the notice arrived
  - the member withdrew the consent, and [the withdrawal method](#dr-1196)
  - the data recipient deleted the collected data and the consent's tokens
  - the data recipient sent [a CDR receipt or a notification](notifications.md#dr-1288): its kind
- <a id="dr-1344"></a>**DR-1344** When another event for the consent is recorded while the data recipient records an event for a request (for example, a collection run during a notice or a withdrawal), the data recipient rereads the stream and checks the request against the new state. Only the consent's state refuses the request. ([CDR Rules][cdr-rules], rule 4.13(1)(a), rule 4.14(3) and rule 9.3(2); [two notices at the same time](arrangement-revocation.md#dr-1233))
- <a id="dr-0840"></a>**DR-0840** The error code of an authorisation flow without authorisation is the bank's OAuth error code, for example `access_denied`. When the bank returns no error code, the code is one of these values. ([JARM, section 2.1][jarm-response]; [Judgement: one business fact for each event type (ADR 0021)][adr-0021])
  - `registration_failed`: [the registration at the bank failed](participation.md#dr-0729)
  - `par_failed`: [the pushed authorisation request failed](authorisation.md#dr-0905)
  - `token_failed`: [the token exchange or the ID token validation failed](authorisation.md#dr-0915)
  - `flow_expired`: [the flow had no authorisation 30 minutes after the consent](#dr-0837)
  - `unknown_error`: the bank's error code is not in the format of an OAuth error code, for example `server error!`
- <a id="dr-0832"></a>**DR-0832** Each version of the consent page text has an identifier, and the repository stores the text of every version. ([CDR Rules][cdr-rules], rule 9.3(2)(h))
- <a id="dr-0833"></a>**DR-0833** For each authorisation flow, the data recipient records the member, the time, the client IP address, the scopes and the sharing period in a table, not in an event. ([CDS: Authentication Flows][cds-authentication-flows]; [no personal information in an event](#dr-0829))

## End of a consent

- <a id="dr-0834"></a>**DR-0834** The collection consent and the use consent cover the same period and expire together at the end of the sharing period, counted from the time of the authorisation. ([CDR Rules][cdr-rules], rule 4.14(1)(d); [Judgement: a collection consent and a use consent on one page](#dr-0850))
- <a id="dr-0835"></a>**DR-0835** Within 1 hour after the use consent expires, the data recipient deletes the collected data and the consent's tokens, and records the deletion. ([CDR Rules][cdr-rules], rule 1.18 and rule 7.13; [Competition and Consumer Act 2010][cdr-act], section 56EO(2); [Judgement: the deletion follows the end of the use consent](#dr-1252))
- <a id="dr-1249"></a>**DR-1249** A consent is not current from its expiry time, even before the data recipient records the expiry. For example, no collection run starts 1 second after the expiry time, and the dashboard shows the consent as expired. ([CDR Rules][cdr-rules], rule 4.3(4), rule 4.14(1)(d) and rule 4.19(1))
- <a id="dr-1250"></a>**DR-1250** The stream records the expiry with the expiry time as the event time. ([CDR Rules][cdr-rules], rule 9.3(3); [event times](#dr-0830))
- <a id="dr-0836"></a>**DR-0836** When a consent expires at the end of its sharing period, the data recipient does not call the bank's CDR Arrangement Revocation endpoint. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation])
- <a id="dr-0837"></a>**DR-0837** A consent with no authorisation 30 minutes after the member agreed produces no connection and no collection. The consent's stream records an authorisation flow without authorisation, and the data recipient refuses the flow's callback. ([Judgement: an authorisation flow of 30 minutes at most](authorisation.md#dr-0951))

## Withdrawal of a consent

A member withdraws a consent with [the action on the dashboard](consumer-dashboard.md#dr-1178), or with [a new connection that replaces a connection that needs attention](authorisation.md#dr-0920). These rules apply to every withdrawal.

- <a id="dr-1196"></a>**DR-1196** A withdrawal ends every current consent of the connection at the time of the request. When the bank has not ended the collection, the withdrawal ends the collection consent and the use consent together. The stream records the withdrawal and its method: the dashboard, or a replacement. ([CDR Rules][cdr-rules], rule 4.13(1)(a), rule 4.14(1)(b) and rule 9.3(2)(b); [DSB CX Guidelines: Consent management (data recipient)][cx-consent-dr]; [Judgement: one withdrawal for the two consents of a connection](#dr-1202))
- <a id="dr-1197"></a>**DR-1197** When a collection consent ends while a collection run is in progress, the run stores no data and the stream records no successful run after the end. ([CDR Rules][cdr-rules], rule 4.3(4) and rule 4.14(1); [no run for a consent that ended](data-collection.md#dr-1025))
- <a id="dr-1198"></a>**DR-1198** When the bank did not end the collection, the data recipient [revokes the consent's arrangement](../../../pkg/cdrclient/DESIGN.md#cdrc-0088) at the bank during the withdrawal request. A 422 from the bank is a success. ([CDR Rules][cdr-rules], rule 4.18AA(2)(a); [CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [Judgement: a revocation in the request of the withdrawal, tried again by a job](#dr-1203))
- <a id="dr-1199"></a>**DR-1199** After the bank accepts the revocation, the data recipient deletes the collected data and the tokens of the consent, and records the deletion. ([CDR Rules][cdr-rules], rule 1.18 and rule 7.13; [the deletion when a consent ends](#dr-0835))
- <a id="dr-0922"></a>**DR-0922** When the revocation gets no response, or a response other than 204 or 422, the data recipient keeps the collected data and the tokens and retries the revocation at the next end-of-consents run. 1 hour after the withdrawal, it deletes them without a revocation. ([CDR Rules][cdr-rules], rule 1.18 and rule 4.18AA; [Judgement: a revocation that is tried again for 1 hour](#dr-0956))
- <a id="dr-1200"></a>**DR-1200** When the revocation fails, the withdrawal still completes for the member: the consent stays ended and the dashboard shows it as withdrawn. ([CDR Rules][cdr-rules], rule 4.14(1)(b); [Judgement: a revocation in the request of the withdrawal, tried again by a job](#dr-1203))
- <a id="dr-1201"></a>**DR-1201** Withdrawing a consent before its authorisation calls no bank, because the consent has no arrangement. The data recipient then refuses the flow's callback, as for [a flow with no authorisation after 30 minutes](#dr-0837). ([CDR Rules][cdr-rules], rule 1.14(1)(c) and rule 4.14(1)(b); [Judgement: each consent on the dashboard, with no time limit](consumer-dashboard.md#dr-1187))

- <a id="dr-1247"></a>**DR-1247** Withdrawing a consent whose collection consent [the bank ended](#dr-1243) ends the use consent. The data recipient calls no bank, deletes the collected data during the withdrawal request, and records the deletion. ([CDR Rules][cdr-rules], rule 1.18, rule 4.13(1)(a) and rule 7.13; [CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]; [Judgement: the deletion follows the end of the use consent](#dr-1252))

## End of the collection by the bank

A bank sends a notice to [the CDR Arrangement Revocation endpoint](arrangement-revocation.md#dr-1212) when the consumer or its operator withdraws the authorisation, or when the customer closes the last open account ([the data holder events that send a notice](../../dataholder/design/end-of-an-arrangement.md#dh-0900)).

- <a id="dr-1243"></a>**DR-1243** When the data recipient accepts a notice, the consent's collection consent expires at the time the notice arrives, and the stream records the notice with the data holder brand ID and that time. ([CDR Rules][cdr-rules], rule 4.14(3), rule 9.3(2)(c) and rule 9.3(3))
- <a id="dr-1244"></a>**DR-1244** After a notice, the use consent stays current until its sharing period ends or it is withdrawn. The data recipient keeps the collected data and the web app shows it. ([CDR Rules][cdr-rules], rule 4.14(3) and its note; [Judgement: the use consent stays current after a notice from the bank](#dr-1251))
- <a id="dr-1245"></a>**DR-1245** After a notice, the data recipient does not call the bank's CDR Arrangement Revocation endpoint for the consent, including at a later withdrawal or when the use consent expires. ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation])
- <a id="dr-1246"></a>**DR-1246** Within 1 hour after a notice, the data recipient deletes the consent's tokens but keeps the `cdr_arrangement_id` and the collected data. ([the bank revokes the tokens at the end](../../dataholder/design/end-of-an-arrangement.md#dh-0908); [CDR Rules][cdr-rules], rule 1.8; [finding a notice's arrangement after the tokens are deleted](arrangement-revocation.md#dr-1230))
- <a id="dr-1259"></a>**DR-1259** A notice also applies to a connection that [needs attention](data-collection.md#dr-1020). The dashboard then shows [the state "Ended by the bank"](consumer-dashboard.md#dr-1254), not "Needs attention". ([CDR Rules][cdr-rules], rule 4.14(3); [Judgement: a connection that needs attention when the bank sends no notice](data-collection.md#dr-1053))

## Judgements

### <a id="dr-0850"></a>DR-0850 A collection consent and a use consent on one page

- Kind: choice
- Basis: Step 1. An accredited person can ask for a collection consent and a use consent, and can bundle the requests ([CDR Rules][cdr-rules], rule 4.3(2) and rule 4.3(2A), Note 1).
- Reason: The data has one use, so one page with one action is the least complex. The two consents have the same data, period and record.

### <a id="dr-0851"></a>DR-0851 The account cluster is required and the transaction cluster is optional

- Kind: choice
- Basis: Step 1. The accredited person can let the consumer select the types of CDR data, or ask the consumer to agree to the types that it presents ([CDR Rules][cdr-rules], rule 4.11(1)(a)). It asks for no more data than it needs ([CDR Rules][cdr-rules], rule 1.8).
- Reason: The app cannot show an account without its name, type and balance, so that cluster is required. The app works without the transactions, so the member chooses whether to share them. The app shows no account number, feature or customer details, so it asks for no detailed account scope, customer scope or `profile` scope.

### <a id="dr-0852"></a>DR-0852 Four sharing periods up to 12 months, with none selected

- Kind: choice
- Basis: Step 1. The consumer selects the period, or agrees to a period that the accredited person presents, and the period is 12 months or less ([CDR Rules][cdr-rules], rule 4.11(1)(b) and rule 4.12(1)). The CDS limits a sharing duration to 31,536,000 seconds ([CDS: Requesting Sharing Duration][cds-sharing-duration]).
- Reason: A short list is easier to use than free entry. 365 days is 12 months or less from any start date, and it is the CDS limit. With no value preselected, the member makes an active choice, and the lab can test every value.

### <a id="dr-0853"></a>DR-0853 No election to delete, because the brand deletes all redundant data

- Kind: choice
- Basis: Step 1. The accredited person lets the consumer make an election "in accordance with rule 4.16" ([CDR Rules][cdr-rules], rule 4.11(1)(e)). Rule 4.16 does not apply when the accredited person has a general policy to delete redundant data and says so when it asks for the consent ([CDR Rules][cdr-rules], rule 4.16(3)).
- Reason: Every data recipient brand deletes all redundant data, and the consent page says so. Rule 4.16 then gives the consumer no right to elect, so the statement and instructions in rule 4.11(3)(h)(ii) and (iii) have nothing to state. The data recipient records no election, and no brand dashboard offers one.

### <a id="dr-0855"></a>DR-0855 A redirection notice on its own page

- Kind: choice
- Basis: Step 1. Data recipients notify consumers of the redirection before the authentication ([CDS: Consent Standards][cds-cx-consent]). A `request_uri` is valid for 10 to 90 seconds ([CDS: Request Object Submission][cds-request-object-submission]).
- Reason: A separate page makes the notice clear after a long consent page. The data recipient sends the pushed authorisation request only when the member continues, so the `request_uri` does not expire while the member reads.

### <a id="dr-0856"></a>DR-0856 One stream for each consent, with one event for each collection run

- Kind: choice
- Basis: Step 1. The accredited data recipient keeps records of consents, their amendments and withdrawals, and collections of CDR data, with the time of each record and of its event ([CDR Rules][cdr-rules], rule 9.3(2) and rule 9.3(3)). The records remain after redundant data is deleted.
- Reason: One event per run (not per call) and one scheduled run a day give about 365 events in a 12-month consent. The data recipient loads that stream without a snapshot ([Judgement: no snapshot of a consent stream](#dr-1346)). Events without personal information or CDR data can remain as records after a deletion.

### <a id="dr-0858"></a>DR-0858 A label for a connected bank, with no block

- Kind: choice
- Basis: Step 3.1. No CDR rule limits a consumer to one consent per data holder. Rule 4.12(2) and rule 1.8 limit a consent to the data that the consumer needs ([CDR Rules][cdr-rules]). Each connection has its own consent and arrangement ([more than one connection](authorisation.md#dr-0918)).
- Reason: A second connection to the same bank collects the same data again, so the label tells the member before they start. A block would stop a lab user who tests a second arrangement at one bank.

### <a id="dr-1202"></a>DR-1202 One withdrawal for the two consents of a connection

- Kind: choice
- Basis: Step 3.3. The consumer can withdraw each consent at any time ([CDR Rules][cdr-rules], rule 4.13(1)). A request to collect is not valid after its collection consent is withdrawn ([CDR Rules][cdr-rules], rule 4.3(4)). The brand asks for the two consents on one page, with one period ([Judgement: a collection consent and a use consent on one page](#dr-0850)).
- Reason: Withdrawing only the collection consent leaves data that no new collection updates, and withdrawing only the use consent leaves a collection with no use. One action with one message is the least complex for the member. A member who wants the data again connects the bank again.

### <a id="dr-1203"></a>DR-1203 A revocation in the request of the withdrawal, tried again by a job

- Kind: choice
- Basis: Step 3.3. After a collection consent expires, the accredited person tells the data holder in accordance with the data standards ([CDR Rules][cdr-rules], rule 4.18AA(2)(a)), using the CDR Arrangement Revocation endpoint ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]). The dashboard changes as soon as practicable ([CDR Rules][cdr-rules], rule 4.19(1)).
- Reason: A revocation during the request ends the arrangement before the member sees the result, so a lab user sees the end at the bank at once. A revocation only in the job adds up to 5 minutes. A bank that does not answer does not stop the withdrawal, and the job retries.

### <a id="dr-0956"></a>DR-0956 A revocation that is tried again for 1 hour

- Kind: choice
- Basis: Step 1. When a collection consent expires, the accredited person notifies the data holder in accordance with the data standards ([CDR Rules][cdr-rules], rule 4.18AA(2)(a)), and the CDS provides the CDR Arrangement Revocation endpoint for the notice ([CDS: CDR Arrangement Revocation endpoint][cds-arrangement-revocation]). The data recipient deletes the redundant data within 1 hour of a consent ending ([the deletion when a consent ends](#dr-0835)).
- Reason: The revocation needs the `cdr_arrangement_id` and the client ID, so the data recipient keeps the tokens until the bank accepts the notice. An unavailable bank delays the deletion for no more than the 1 hour that follows an expired consent.

### <a id="dr-1251"></a>DR-1251 The use consent stays current after a notice from the bank

- Kind: choice
- Basis: Step 1. When a data holder notifies the withdrawal of an authorisation, the collection consent expires. The note to the rule says that the use consent for data that the accredited person has already collected does not expire ([CDR Rules][cdr-rules], rule 4.14(3)). Data is redundant data only when the entity no longer needs it for a purpose that the rules permit ([Competition and Consumer Act 2010][cdr-act], section 56EO(2)).
- Reason: The data then stays for the use that the member agreed to, and a lab user sees the effect of rule 4.14(3). Deleting at the notice would leave a current use consent with no data. The member can withdraw the use consent on the dashboard at any time, and [the collection expiry notification](notifications.md#dr-1274) tells the member so.

### <a id="dr-1252"></a>DR-1252 The deletion follows the end of the use consent

- Kind: choice
- Basis: Step 1. The brand deletes redundant data and says so at the consent ([CDR Rules][cdr-rules], rule 4.17(1)(a)). Rule 7.12 therefore does not apply, and rule 7.13 applies the CDR data deletion process to the redundant data ([CDR Rules][cdr-rules], rule 7.12, rule 7.13 and rule 1.18). The collected data has a use while the use consent is current ([Competition and Consumer Act 2010][cdr-act], section 56EO(2)).
- Reason: The collection consent ending does not by itself make the data redundant. The use consent ending does, because the brand has no other use for the data. The 1 hour is a lab choice, because the Act and the Rules set no time limit.

### <a id="dr-1346"></a>DR-1346 No snapshot of a consent stream

- Kind: choice
- Basis: Step 3.3. The event store loads every event of a stream and has no snapshot ([Judgement: event-sourced state (ADR 0003)][adr-0003]). One scheduled run a day gives about 365 run events in a 12-month consent ([one scheduled run a day](data-collection.md#dr-1050)).
- Reason: A stream of about 365 events needs no snapshot, and a snapshot is a second state to keep current. If loading a consent becomes too slow for a web app page, the next step is a stream per collection run.

[adr-0003]: ../../../docs/adr/0003-event-sourcing.md
[adr-0021]: ../../../docs/adr/0021-record-one-business-fact-in-each-event-type.md
[cdr-act]: https://www.legislation.gov.au/C2004A00109/latest/text
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-arrangement-revocation]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-arrangement-revocation-endpoint
[cds-authentication-flows]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#authentication-flows
[cds-banking-language]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#banking-and-non-bank-lending-language
[cds-cx-authentication]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_common-authentication-standards
[cds-cx-consent]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_consent-standards
[cx-consent-dr]: https://cx.dsb.gov.au/consent-management/consent-management-data-recipient
[cds-data-language]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-language-standards-common
[cds-get-dh-brands]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api_get-data-holder-brands
[cds-request-object-submission]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#request-object-submission
[cds-sharing-duration]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#requesting-sharing-duration
[jarm-response]: https://openid.net/specs/oauth-v2-jarm.html#name-the-jwt-response-document
