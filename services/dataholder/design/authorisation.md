# Mock data holder: Authorisation

This area covers the authorisation page where the consumer authorises disclosure, the authorisation response, the CDR arrangement and how the consumer pages look.

## Authorisation page

After authentication, one page asks the consumer to authorise disclosure of CDR data. The [authorisation server library](../../../pkg/authserver/design/authorisation-request.md) defines the authorisation request that starts the flow.

- <a id="dh-0800"></a>**DH-0800** After the consumer authenticates, the data holder shows one authorisation page that asks for authorisation to disclose CDR data. ([CDR Rules][cdr-rules], rule 4.5 and rule 4.22)
- <a id="dh-0801"></a>**DH-0801** The authorisation page shows the accredited person's name: the registration's `legal_entity_name`, or its `org_name` when the registration has no `legal_entity_name`. ([CDR Rules][cdr-rules], rule 4.23(1)(a); [CX Guidelines: Authorisation to disclose][cx-authorise]; [Judgement: three data recipient names from the registration on the authorisation page](#dh-0850))
- <a id="dh-0802"></a>**DH-0802** The authorisation page also shows the data recipient's brand name (`org_name`) and the software product's name (`client_name`) from the registration. ([CDS: SSA Definition][cds-ssa-definition]; [Judgement: three data recipient names from the registration on the authorisation page](#dh-0850))
- <a id="dh-0803"></a>**DH-0803** For each requested scope in the table below, the authorisation page shows the CDS data cluster language and permission language word for word. ([CDS: Data Language Standards][cds-data-language]; [CDS: Banking Language][cds-banking-language]; [CDS: Customer Language][cds-customer-language])
- <a id="dh-0804"></a>**DH-0804** When the request has the scope `openid`, the authorisation page shows no data cluster for it. ([CDS: Data Language Standards][cds-data-language])

| ID | Requested scope | Data cluster | Permissions | Source |
|---|---|---|---|---|
| <a id="dh-0805"></a>**DH-0805** | `common:customer.basic:read` | Name and occupation | Name; Occupation | [CDS: Customer Language][cds-customer-language] |
| <a id="dh-0806"></a>**DH-0806** | `bank:accounts.basic:read` | Account name, type and balance | Name of account; Type of account; Account balance | [CDS: Banking Language][cds-banking-language] |
| <a id="dh-0807"></a>**DH-0807** | `bank:accounts.detail:read`, with `bank:accounts.basic:read` | Account numbers and features | Account number; Interest rates; Fees; Discounts; Account terms; Account mail address | [CDS: Banking Language][cds-banking-language] |
| <a id="dh-0808"></a>**DH-0808** | `bank:accounts.detail:read`, without `bank:accounts.basic:read` | Account balance and details | Name of account; Type of account; Account balance; Account number; Interest rates; Fees; Discounts; Account terms; Account mail address | [CDS: Banking Language][cds-banking-language] |
| <a id="dh-0809"></a>**DH-0809** | `bank:transactions:read` | Transaction details | Incoming and outgoing transactions; Amounts; Dates; Descriptions of transactions; Who you have sent money to and received money from | [CDS: Banking Language][cds-banking-language] |
| <a id="dh-0810"></a>**DH-0810** | `profile` | Name | Full name and title(s) | [CDS: Customer Language][cds-customer-language] |

- <a id="dh-0811"></a>**DH-0811** When the request's `sharing_duration` is absent, 0, or 24 hours or less, the authorisation page says that the disclosure is on one occasion. ([CDR Rules][cdr-rules], rule 4.23(1)(d); [CDS: Requesting Sharing Duration][cds-sharing-duration]; [Judgement: a disclosure on one occasion ends at the revocation of its refresh token](end-of-an-arrangement.md#dh-0950))
- <a id="dh-0812"></a>**DH-0812** When the `sharing_duration` is more than 24 hours, the authorisation page says that the disclosure is for a period, and shows the duration and the date the sharing ends. ([CDR Rules][cdr-rules], rule 4.23(1)(e); [CX Guidelines: Authorisation to disclose][cx-authorise])
- <a id="dh-0813"></a>**DH-0813** The authorisation page shows the duration in days and hours, and shows one year for the longest duration. For example, a duration of 90,000 seconds is "1 day and 1 hour". ([Judgement: UTC times and durations in days and hours on the authorisation page](#dh-0851))
- <a id="dh-0814"></a>**DH-0814** The authorisation page shows the date the sharing ends in UTC, labelled "UTC". ([Judgement: UTC times and durations in days and hours on the authorisation page](#dh-0851))
- <a id="dh-0815"></a>**DH-0815** The authorisation page says that the data includes data from before the authorisation that the data holder holds for the selected accounts. ([CDR Rules][cdr-rules], rule 4.23(1)(b); [Judgement: a period that includes the data from before the authorisation](#dh-0852))
- <a id="dh-0816"></a>**DH-0816** The authorisation page says that the consumer can withdraw the authorisation at any time, and how. The text reads "You can stop the sharing at any time. Sign in to <brand name> online banking and go to Data sharing, or ask <brand name>". ([CDR Rules][cdr-rules], rule 4.23(1)(f) and (g), rule 4.25(1); [Judgement: instructions that name the two methods to withdraw, with no link](#dh-0853))
- <a id="dh-2603"></a>**DH-2603** The authorisation page shows each data cluster as a heading and a list of its permissions. The permissions are always visible, so the consumer does not need to open a control to read them. ([the list of groups](../../../web/packages/ui/design/consumer-pages.md#ui-0383); [Judgement: data clusters that are always visible](#dh-2611))
- <a id="dh-0817"></a>**DH-0817** The withdrawal instructions on the authorisation page contain no link. ([CDR Rules][cdr-rules], rule 4.24(d); [Judgement: instructions that name the two methods to withdraw, with no link](#dh-0853))
- <a id="dh-0818"></a>**DH-0818** The authorisation page asks for no information other than the account selection, offers no other products or services and refers to no other documents. ([CDR Rules][cdr-rules], rule 4.24)

## Account selection

- <a id="dh-0819"></a>**DH-0819** When the request has a scope with the prefix `bank:`, the authorisation page lists each of the customer's open accounts with its display name and masked number. For example: "Everyday xxx-xxx xxxxx1234". ([CDS: Authorisation Standards][cds-authorisation-standards])
- <a id="dh-2639"></a>**DH-2639** When the authorisation page lists accounts, it also lists each of the customer's closed accounts with its display name, masked number and the reason the consumer cannot select it. The consumer cannot select a closed account. ([CDR Support: Closed accounts in the banking and non-bank lenders sectors][support-closed-accounts]; [CX Guidelines: Authorisation to disclose][cx-authorise])
- <a id="dh-0820"></a>**DH-0820** When the authorisation page lists accounts, no account is selected before the consumer selects it. ([CDS: Authorisation Standards][cds-authorisation-standards])
- <a id="dh-0821"></a>**DH-0821** When the authorisation page lists accounts, the consumer selects one or more of them and cannot confirm with none selected. ([CDS: Authorisation Standards][cds-authorisation-standards])
- <a id="dh-0822"></a>**DH-0822** When the request has no scope with the prefix `bank:`, the authorisation page shows no account selection. ([CDS: Authorisation Standards][cds-authorisation-standards])
- <a id="dh-0823"></a>**DH-0823** When the customer has no open account, the authorisation page says that the customer has no open account at the brand and cannot share data, and the consumer can only cancel. This rule applies to every request, even one with no scope with the prefix `bank:`. ([CDR Rules][cdr-rules], rule 4.5(1)(c); [CX Guidelines: Authorisation to disclose][cx-authorise]; [Judgement: only a cancel for a customer with no open account](#dh-0855))

## Confirmation and cancel

- <a id="dh-0824"></a>**DH-0824** The authorisation page has one control to confirm and one to cancel. ([CDS: Authorisation Standards][cds-authorisation-standards])
- <a id="dh-0825"></a>**DH-0825** When the consumer cancels, the flow ends with the error `access_denied` in the [authorisation response](../../../pkg/authserver/design/authorisation-request.md#auth-0104). ([CDR Support: Error scenarios and responses][support-error-scenarios])
- <a id="dh-0826"></a>**DH-0826** When a confirmation meets one of these conditions, the data holder creates no arrangement. It shows the authorisation page again with status 400, and the flow continues. ([CDS: Authorisation Standards][cds-authorisation-standards]; [Judgement: the page again with 400 for a confirmation that breaks an account rule](#dh-0856))
  - no account, for a request with a scope with the prefix `bank:`
  - an account that does not belong to the customer
  - an account that is closed
  - a customer with no open account
- <a id="dh-0827"></a>**DH-0827** When the consumer confirms, the data holder creates a [CDR arrangement](#dh-0832). The flow then ends with an authorisation code in the [authorisation response](../../../pkg/authserver/design/authorisation-request.md#auth-0107). ([CDS: Authorization Code Flow][cds-code-flow])

## Authorisation response

The authorisation server library defines the authorisation response: [the redirect with a signed JWT in the `response` parameter](../../../pkg/authserver/design/authorisation-request.md#auth-0104), [the `code`, or the `error` and `error_description`](../../../pkg/authserver/design/authorisation-request.md#auth-0107), [no encryption](../../../pkg/authserver/design/authorisation-request.md#auth-0108) and [a code that is valid for 60 seconds and for one use](../../../pkg/authserver/design/authorisation-request.md#auth-0109).

## CDR arrangement

- <a id="dh-0828"></a>**DH-0828** An arrangement records these values. ([CDS: CDR Arrangement ID][cds-arrangement-id]; [CDR Rules][cdr-rules], rule 9.3(1))
  - the customer
  - the client
  - the requested scopes
  - the account identifier of each selected account
  - the time of the confirmation
  - the sharing duration
- <a id="dh-0829"></a>**DH-0829** An arrangement records the data recipient names that the authorisation page showed: the `client_name`, the `org_name` and, when the registration has one, the `legal_entity_name`, as they were at the confirmation. ([CDR Rules][cdr-rules], rule 9.3(1)(a); [Judgement: the arrangement keeps the data recipient names of the authorisation](#dh-0857))
- <a id="dh-0830"></a>**DH-0830** When the registration changes after the confirmation, the data recipient names in the arrangement do not change. For example, a `PUT` with a new `client_name` does not change the name on the consumer dashboard. ([Judgement: the arrangement keeps the data recipient names of the authorisation](#dh-0857))
- <a id="dh-0831"></a>**DH-0831** The `cdr_arrangement_id` is a random RFC 4122 UUID and does not identify the consumer. ([CDS: CDR Arrangement ID][cds-arrangement-id])
- <a id="dh-0832"></a>**DH-0832** Each confirmation creates a new arrangement, so a consumer can have several arrangements with one software product. ([CDR Support: Concurrent consent and arrangement ID requirements][support-concurrent-consent])
- <a id="dh-0833"></a>**DH-0833** An arrangement starts at the confirmation. When the software product does not exchange the authorisation code, the arrangement remains without a token. ([CDR Support: Failure to obtain token within Authorisation Code expiry period][support-code-expiry]; [Judgement: the start of an arrangement at the confirmation](#dh-0858))
- <a id="dh-0834"></a>**DH-0834** An arrangement's sharing ends at the confirmation time plus the sharing duration. With a sharing duration of 0, it ends at the confirmation plus the [access token lifetime](../../../pkg/authserver/design/tokens-of-an-arrangement.md#auth-0207), for example 5 minutes after the confirmation. An arrangement can [end before that time](end-of-an-arrangement.md#dh-0900). ([CDS: Requesting Sharing Duration][cds-sharing-duration]; [Judgement: an arrangement with the sharing duration 0 ends when its access token expires](end-of-an-arrangement.md#dh-2619))

## Presentation of the consumer pages

These rules apply to every authentication and authorisation page. [Consumer authentication](consumer-authentication.md) defines the content of the authentication pages.

- <a id="dh-0835"></a>**DH-0835** Each consumer page shows the brand's logo and name and uses the brand's colours. The logo's text alternative is the brand name. ([WCAG 2.2, SC 1.1.1][wcag-1-1-1]; [Judgement: the brand that the consumer selected on the consumer pages](#dh-0859))
- <a id="dh-0836"></a>**DH-0836** Each consumer page names the data holder by its brand name. For example, a page that refuses a request says "<brand name> cannot continue" or "<brand name> cannot use this form". ([Judgement: the brand that the consumer selected on the consumer pages](#dh-0859))
- <a id="dh-2600"></a>**DH-2600** Each page of the flow has a [step indicator](../../../web/packages/ui/design/consumer-pages.md#ui-0370) with 3 steps: the first authentication page is "Step 1 of 3", the OTP page "Step 2 of 3" and the authorisation page "Step 3 of 3". ([Judgement: three steps in the flow](#dh-2610))
- <a id="dh-2601"></a>**DH-2601** A page that refuses a request or form has no step indicator. ([Judgement: three steps in the flow](#dh-2610))
- <a id="dh-2602"></a>**DH-2602** The [hero sentence](../../../web/packages/ui/design/consumer-pages.md#ui-0366) of each page of the flow names the data recipient by its brand name and names the data holder's brand. For example, the hero sentence "Acme Budget asks for your data from Wattle Bank" names both. ([the data recipient's brand name](consumer-authentication.md#dh-1215); [Judgement: the brand that the consumer selected on the consumer pages](#dh-0859))
- <a id="dh-0837"></a>**DH-0837** Each consumer page has a footer with the text "<brand name> is not a real bank and this is just a demonstration. CDR Lab has no affiliation with any real bank nor the ACCC, DSB, or any real CDR participant." The footer contains no link. ([CDS: Common Authentication Standards][cds-cx-authentication]; [Judgement: a footer that says the pages are a demonstration](#dh-0860))
- <a id="dh-0838"></a>**DH-0838** The data holder supplies the footer text, and a brand directory cannot change or remove it. ([Judgement: a footer that says the pages are a demonstration](#dh-0860))
- <a id="dh-0839"></a>**DH-0839** Accessibility: each consumer page meets WCAG 2.2 Level AA, and the automated accessibility checks pass. ([CDS: Accessibility Standards][cds-accessibility]; [Judgement: one design system for all UIs (ADR 0016)][adr-0016])
- <a id="dh-0840"></a>**DH-0840** Accessibility: each consumer page is usable at a viewport width of 320 CSS px without horizontal scrolling. ([WCAG 2.2, SC 1.4.10][wcag-1-4-10])
- <a id="dh-0841"></a>**DH-0841** The consumer pages follow the design system's [consumer pages design guide](../../../web/packages/ui/design/consumer-pages.md). Their styles are a design system stylesheet that the data holder embeds, plus the brand's styles. ([Judgement: one design system for all UIs (ADR 0016)][adr-0016])
- <a id="dh-0842"></a>**DH-0842** Each consumer page works without JavaScript and runs no script. ([Judgement: consumer pages with no script and no content from other hosts](#dh-0861))
- <a id="dh-0843"></a>**DH-0843** Each consumer page loads styles, fonts and images only from the same origin, and no content from other hosts. ([Judgement: consumer pages with no script and no content from other hosts](#dh-0861))
- <a id="dh-0844"></a>**DH-0844** Each consumer page sets the Content Security Policy `default-src 'none'; style-src 'self'; font-src 'self'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'`, with no `form-action`. ([MDN: CSP][mdn-csp]; [Judgement: a same-origin Content Security Policy with no form-action](#dh-0862))
- <a id="dh-0845"></a>**DH-0845** The data holder protects each consumer page form against cross-site request forgery. A form that does not come from a page of the flow, in the browser that started the flow, gets 403, and the flow continues. ([Judgement: consumer pages with no script and no content from other hosts](#dh-0861))
- <a id="dh-0846"></a>**DH-0846** The data holder serves the stylesheet at `/static/consumer.css` and the fonts at `/static/fonts/` on the public listener without authentication. ([Judgement: consumer pages with no script and no content from other hosts](#dh-0861); [the cache rule for a fixed file](../../../pkg/platform/asset/DESIGN.md#asset-0001))
- <a id="dh-0847"></a>**DH-0847** The data holder serves the brand's logo, mark and styles on the public listener without authentication. They contain no CDR data. A browser [revalidates each file before using it](../../../pkg/platform/asset/DESIGN.md#asset-0001). ([Judgement: consumer pages with no script and no content from other hosts](#dh-0861))
- <a id="dh-2090"></a>**DH-2090** The public listener serves the brand's styles at `/brand/styles.css`, its logo at `/brand/logo.svg` and its mark at `/brand/mark.svg`. ([Judgement: brand files at fixed paths under `/brand/`](#dh-2120))

## Judgements

### <a id="dh-0850"></a>DH-0850 Three data recipient names from the registration on the authorisation page

- Kind: choice
- Basis: Step 3.3. Rule 4.23(1)(a) requires the accredited person's name ([CDR Rules][cdr-rules]), and the CX Guidelines say that this is the legal entity name ([CX Guidelines: Authorisation to disclose][cx-authorise]). The SSA definition says that `client_name` and `org_name` are for the consumer "during authorization" ([CDS: SSA Definition][cds-ssa-definition]).
- Reason: All three names meet each source. The names come from the registration because the data holder does not read participant data from the Register.

### <a id="dh-0851"></a>DH-0851 UTC times and durations in days and hours on the authorisation page

- Kind: choice
- Basis: Step 3.3. No source defines a time zone or format for the page. All data holder times are UTC ([ADR 0012][adr-0012]).
- Reason: A time zone other than UTC would be only for display, and a time zone for each brand is one more setting that the lab does not need. A duration in days and hours is exact to the hour for every value that a software product can request.

### <a id="dh-0852"></a>DH-0852 A period that includes the data from before the authorisation

- Kind: choice
- Basis: Step 3.3. Rule 4.23(1)(b) requires the period of time to which the requested CDR data relates ([CDR Rules][cdr-rules]). An authorisation request has no such period: the software product supplies a date range only in each data request.
- Reason: The statement is correct for every request that the authorisation permits.

### <a id="dh-0853"></a>DH-0853 Instructions that name the two methods to withdraw, with no link

- Kind: choice
- Basis: Step 3.1. Rule 4.23(1)(g) requires instructions, and rule 4.24(d) forbids references to other documents in the authorisation process ([CDR Rules][cdr-rules]). The CDS also forbids other documents and services in the flow ([CDS: Common Authentication Standards][cds-cx-authentication]).
- Reason: The text names the two methods in rule 4.25(1). A description of the consumer dashboard is the instruction that rule 4.23(1)(g) requires, not another document or service. The online bank site also has no link to the authorisation page ([the site has no link to the consumer pages](online-bank-site-sign-in.md#dh-2059)).

### <a id="dh-0855"></a>DH-0855 Only a cancel for a customer with no open account

- Kind: choice
- Basis: Step 3.3. Rule 4.5(1)(c) asks for an authorisation only for a request on behalf of an eligible CDR consumer, and rule 4.26(1)(c) expires an authorisation when the consumer is not eligible ([CDR Rules][cdr-rules]). The CX Guidelines cover unavailable accounts, not an ineligible consumer ([CX Guidelines: Authorisation to disclose][cx-authorise]).
- Reason: The page follows the same pattern as for a request with a scope with the prefix `bank:` and no open account.

### <a id="dh-0856"></a>DH-0856 The page again with 400 for a confirmation that breaks an account rule

- Kind: choice
- Basis: Step 3.3. The CDS requires the consumer to select accounts, and defines no response for a form that breaks the rule ([CDS: Authorisation Standards][cds-authorisation-standards]).
- Reason: A browser sends such a form only when the consumer selects nothing or the form has been altered, and the consumer can correct the first case. An account belonging to a different customer gets the same response, so the response does not reveal which identifiers exist.

### <a id="dh-0857"></a>DH-0857 The arrangement keeps the data recipient names of the authorisation

- Kind: choice
- Basis: Step 3.3. Rule 9.3 requires records of each authorisation, and rule 7.9(1)(c) requires that the dashboard identifies the data recipient ([CDR Rules][cdr-rules]). The ACCC recommends that a data holder's dashboard show the data recipient's brand name, software product name and legal entity name ([CDR Support: Dashboards][support-dashboards]).
- Reason: The authorisation page showed these names to the consumer. A record that changes with the registration is not a record of the authorisation. The names also survive a `DELETE` of the registration.

### <a id="dh-0858"></a>DH-0858 The start of an arrangement at the confirmation

- Kind: choice
- Basis: Step 2. When the software product does not exchange the code, the data holder's action "is at the discretion of the DH" ([CDR Support: Failure to obtain token within Authorisation Code expiry period][support-code-expiry]).
- Reason: The arrangement then has no token and no party can use it, so a second step to remove it adds nothing.

### <a id="dh-0859"></a>DH-0859 The brand that the consumer selected on the consumer pages

- Kind: choice
- Basis: Step 3.1. The CDS and the CX Guidelines set no rule for the data holder's brand on these pages ([CDS: Common Authentication Standards][cds-cx-authentication]).
- Reason: A consumer expects to see the brand they selected, and can then see which brand shares the data.

### <a id="dh-0860"></a>DH-0860 A footer that says the pages are a demonstration

- Kind: choice
- Basis: Step 3.1. The CDS forbids references to other documents and services in the flow ([CDS: Common Authentication Standards][cds-cx-authentication]), so the footer has no link.
- Reason: A realistic copy of a bank page must not deceive anyone, so a user's brand directory cannot remove the footer.

### <a id="dh-0861"></a>DH-0861 Consumer pages with no script and no content from other hosts

- Kind: choice
- Basis: Step 3.2. The CDS sets no rule for scripts or content from other hosts on these pages ([CDS: Accessibility Standards][cds-accessibility]). The pages remain Go pages without script ([ADR 0014][adr-0014]).
- Reason: The conformance suite and assistive technology can then use the pages. The pages are an authentication surface, so they load nothing from a different origin and protect each form. The styles, fonts and brand files contain no CDR data, so they need no authentication.

### <a id="dh-0862"></a>DH-0862 A same-origin Content Security Policy with no form-action

- Kind: choice
- Basis: Step 3.2. The pages need only their stylesheets, fonts and logo, from the same origin, and no script ([MDN: CSP][mdn-csp]).
- Reason: The policy permits only these. Some browsers apply `form-action` to the redirect after a form as well ([MDN: form-action][mdn-csp-form-action]), and the last form of the flow redirects to the data recipient.

### <a id="dh-2120"></a>DH-2120 Brand files at fixed paths under `/brand/`

- Kind: choice
- Basis: Step 3.3. The `logoUri` of the brand on the Register needs a fixed URL on the public base URI ([the logo on the public base URI](brand.md#dh-0313)), and the CDS defines no path for the other brand files.
- Reason: The brand's files share one prefix, and the online bank site uses the same paths. The selector has higher specificity than the design system tokens' `:root`.

### <a id="dh-2610"></a>DH-2610 Three steps in the flow

- Kind: choice
- Basis: Step 3.3. The CDS gives no rule for a step indicator in the authorisation flow ([CDS: Common Authentication Standards][cds-cx-authentication]).
- Reason: The flow always has three pages: the user identifier, the OTP and the authorisation. The consumer sees how much of the flow is left. A refusal ends the flow, so it is not a step.

### <a id="dh-2611"></a>DH-2611 Data clusters that are always visible

- Kind: choice
- Basis: Step 3.3. The CDS requires the data cluster language and the permission language word for word, but it gives no rule for their display ([CDS: Data Language Standards][cds-data-language]).
- Reason: A permission that the consumer must open to read is easy to miss.

[adr-0012]: ../../../docs/adr/0012-utc-for-all-times.md
[adr-0014]: ../../../docs/adr/0014-web-uis-as-embedded-react-single-page-applications.md
[adr-0016]: ../../../docs/adr/0016-design-system-on-shadcn-base-ui-and-dtcg-tokens.md
[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cx-authorise]: https://cx.dsb.gov.au/authorise/authorisation-to-disclose
[cds-accessibility]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#accessibility-standards
[cds-arrangement-id]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-arrangement-id
[cds-authorisation-standards]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#authorisation-standards
[cds-banking-language]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#banking-and-non-bank-lending-language
[cds-code-flow]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#authorization-code-flow
[cds-customer-language]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#customer-language-common
[cds-cx-authentication]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#consumer-experience_common-authentication-standards
[cds-data-language]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-language-standards-common
[cds-sharing-duration]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#requesting-sharing-duration
[cds-ssa-definition]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#ssa-definition
[mdn-csp]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy
[mdn-csp-form-action]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy/form-action
[mdn-csp-sandbox]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy/sandbox
[support-code-expiry]: https://cdr-support.zendesk.com/hc/en-us/articles/360004665496
[support-concurrent-consent]: https://cdr-support.zendesk.com/hc/en-us/articles/4407560834959
[support-closed-accounts]: https://cdr-support.zendesk.com/hc/en-us/articles/14519397304079
[support-dashboards]: https://cdr-support.zendesk.com/hc/en-us/articles/6140622825231
[support-error-scenarios]: https://cdr-support.zendesk.com/hc/en-us/articles/5729181240591
[wcag-1-1-1]: https://www.w3.org/TR/WCAG22/#non-text-content
[wcag-1-4-10]: https://www.w3.org/TR/WCAG22/#reflow
