# Mock data recipient: Authorisation

This area covers the data recipient's authorisation flow at a bank, after [the consent](consent.md): the pushed authorisation request, the browser redirect, the callback, the tokens and the connection that the flow creates. The [CDR client library](../../../pkg/cdrclient/DESIGN.md) defines the protocol of each call.

## Start of the flow

- <a id="dr-0900"></a>**DR-0900** When the member continues from the redirection notice, the data recipient [pushes an authorisation request](../../../pkg/cdrclient/DESIGN.md#cdrc-0060) to the bank. The API then returns [the URL of the authorisation endpoint](../../../pkg/cdrclient/DESIGN.md#cdrc-0064), and the web app opens it in the browser. ([CDS: Authentication Flows][cds-authentication-flows]; [RFC 9126, section 4][rfc9126-authorise]; [Judgement: the API gives the URL of the authorisation endpoint](#dr-0955))
- <a id="dr-0901"></a>**DR-0901** The data recipient gets the bank's endpoints from the OpenID Provider configuration at the brand's `infosecBaseUri` on the Register. ([CDS: Participant Endpoints][cds-participant-endpoints]; [the endpoints from the configuration](../../../pkg/cdrclient/DESIGN.md#cdrc-0022))
- <a id="dr-0902"></a>**DR-0902** The request object's `scope` is `openid` plus the scopes of the data clusters that the member agreed to, and no other scope. ([CDS: Scopes and Claims][cds-scopes-and-claims]; [Judgement: the account cluster is required and the transaction cluster is optional](consent.md#dr-0851))
- <a id="dr-0903"></a>**DR-0903** The request object's `redirect_uri` is [the software product's redirect URI](participation.md#dr-0702). ([CDS: Request Object, Data Recipient Software Products][cds-request-object-dr])
- <a id="dr-0904"></a>**DR-0904** The data recipient keeps each flow's `state`, `nonce`, code verifier, consent and session on the server. The browser receives none of them, except the `state` in the authorisation response. ([RFC 9700, section 4.7.1][rfc9700-csrf]; [the browser gets no token](web-app.md#dr-0202))
- <a id="dr-0905"></a>**DR-0905** When the pushed authorisation request fails, the web app shows a page that says the bank cannot be connected now, and the consent's stream records [an authorisation flow with no authorisation](consent.md#dr-0831). ([RFC 9126, section 2.3][rfc9126-errors])

## Callback

- <a id="dr-0906"></a>**DR-0906** The redirect URI page sends the `response` parameter to the API with `POST`, then removes the query from the page address. ([JARM, section 2.3.1][jarm-query]; [Judgement: the callback page posts the response to the API](#dr-0950))
- <a id="dr-0907"></a>**DR-0907** The data recipient accepts a callback only in the session that started its flow. When the session is different or has ended, the web app shows the sign-in page and the data recipient does not complete the flow. ([RFC 9700, section 4.7.1][rfc9700-csrf]; [each page with member data needs a session](sign-in.md#dr-0412))
- <a id="dr-0908"></a>**DR-0908** The data recipient [validates the authorisation response](../../../pkg/cdrclient/DESIGN.md#cdrc-0070) and [its `state`](../../../pkg/cdrclient/DESIGN.md#cdrc-0071). When validation fails, it completes no flow and records no authorisation. ([FAPI 1.0 Advanced, section 5.2.3.2][fapi-advanced-client-jarm])
- <a id="dr-0909"></a>**DR-0909** The data recipient accepts each flow once only. A second callback for a flow gets the same page as an invalid callback. ([RFC 6749, section 10.5][rfc6749-code-reuse])
- <a id="dr-0910"></a>**DR-0910** When a valid response has `error`, the consent's stream records the error code, and the web app shows a page that says the bank did not authorise the sharing, with an action to go to the home page. ([JARM, section 2.1][jarm-response]; [Judgement: a page for each outcome of the flow](#dr-0952))
- <a id="dr-0911"></a>**DR-0911** When the error is `access_denied`, the page says that the member cancelled at the bank and that the brand collects no data. ([CDR Support: Error scenarios and responses][support-error-scenarios]; [Judgement: a page for each outcome of the flow](#dr-0952))

## Tokens

- <a id="dr-0912"></a>**DR-0912** When the response has a code, the data recipient [exchanges the code](../../../pkg/cdrclient/DESIGN.md#cdrc-0080) and [validates the ID token](../../../pkg/cdrclient/DESIGN.md#cdrc-0083). ([CDS: Tokens][cds-tokens])
- <a id="dr-0913"></a>**DR-0913** The data recipient stores the access token, the refresh token, each token's expiry time and the consent's `cdr_arrangement_id` in a table, not in an event. It does not store the ID token or the `sub`. ([Judgement: tokens in a table, not in the events](#dr-0953); [CDR Rules][cdr-rules], rule 1.8)
- <a id="dr-0914"></a>**DR-0914** The consent's expiry time is the time of the token response plus the request's `sharing_duration`. ([CDS: Requesting Sharing Duration][cds-sharing-duration]; [CDR Rules][cdr-rules], rule 4.14(1)(d))
- <a id="dr-0915"></a>**DR-0915** When the token exchange or ID token validation fails, the consent's stream records an authorisation flow with no authorisation, and the web app shows a page that says the connection failed and the member can try again. ([CDS: Tokens][cds-tokens]; [Judgement: a page for each outcome of the flow](#dr-0952))

## Connection

- <a id="dr-0916"></a>**DR-0916** A consent with an authorisation is a connection. After the token response, the data recipient starts the connection's [first collection run](data-collection.md#dr-1003). ([CDR Rules][cdr-rules], rule 4.4)
- <a id="dr-0917"></a>**DR-0917** After the token response, the web app shows the home page with the new connection, and says that the brand is fetching the data. ([Judgement: a page for each outcome of the flow](#dr-0952))
- <a id="dr-0918"></a>**DR-0918** A member can have more than one connection, including several to the same bank. Each connection has its own consent and arrangement. ([the new arrangement for each authorisation](../../dataholder/design/authorisation.md#dh-0832))
- <a id="dr-0919"></a>**DR-0919** When a connection [needs attention](data-collection.md#dr-1020), the web app offers to connect the bank again. The new connection starts with a new consent page. ([Judgement: a new connection replaces a connection that needs attention](#dr-0954))
- <a id="dr-1204"></a>**DR-1204** The consent page of a new connection from that offer says that the new connection withdraws the consent of the connection that needs attention when the new connection completes, and that the withdrawal cannot be reversed. Before the member agrees, it lists these consequences of the withdrawal in the words of [the withdrawal dialog](consumer-dashboard.md#dr-1180). ([CDR Rules][cdr-rules], rule 1.14(1)(d) and rule 4.13(1)(a); [no more runs for a connection that needs attention](data-collection.md#dr-1021); [Judgement: a replacement is a withdrawal on the dashboard](#dr-1205))
  - The brand deletes the accounts, balances and transactions that it collected from the bank, within 1 hour.
  - The brand tells the bank to stop sharing.
- <a id="dr-0920"></a>**DR-0920** When a new connection to a bank completes from that offer, the data recipient [withdraws the consent](consent.md#dr-1196) of the connection that needed attention, with the replacement method. The revocation and deletion that apply to [every withdrawal](consent.md#dr-1198) apply here too. ([CDR Rules][cdr-rules], rule 4.13(1)(a), rule 1.18 and rule 4.18AA; [Judgement: a new connection replaces a connection that needs attention](#dr-0954); [Judgement: a replacement is a withdrawal on the dashboard](#dr-1205))
- <a id="dr-0921"></a>**DR-0921** The consent of a new connection from that offer carries the ID of the consent that needs attention. The data recipient records no consent with that ID unless the consent with that ID is a connection of the member at the same bank that needs attention. ([Judgement: a new connection replaces a connection that needs attention](#dr-0954))

## Judgements

### <a id="dr-0950"></a>DR-0950 The callback page posts the response to the API

- Kind: choice
- Basis: Step 3.2. The bank redirects the browser to the redirect URI with the `response` in the query ([JARM, section 2.3.1][jarm-query]). The web app is a single-page application, and no change uses a `GET` request ([the requests that are not `GET`](sign-in.md#dr-0411)).
- Reason: A `POST` keeps the change out of a `GET`, and the API receives the response in a body that no URL log records. The page removes the query, so the response is not in the browser history.

### <a id="dr-0951"></a>DR-0951 An authorisation flow of 30 minutes at most

- Kind: choice
- Basis: Step 3.3. A data holder flow ends 10 minutes after the request ([when a data holder flow ends](../../../pkg/authserver/design/authorisation-request.md#auth-0103)), and its authorisation response is valid for 10 minutes ([the response lifetime](../../../pkg/authserver/design/authorisation-request.md#auth-0106)).
- Reason: 30 minutes covers the consent, the flow at the bank and the response. The data recipient can then free each flow that the member abandoned.

### <a id="dr-0952"></a>DR-0952 A page for each outcome of the flow

- Kind: choice
- Basis: Step 3.3. The CDS defines no data recipient page for after the authorisation.
- Reason: The member must know whether the bank shares the data. A page for each outcome tells the member what happened and what to do next.

### <a id="dr-0953"></a>DR-0953 Tokens in a table, not in the events

- Kind: choice
- Basis: Step 3.2. A token grants access to CDR data until it expires. The events remain as records after the data recipient deletes the data ([one stream for each consent](consent.md#dr-0856)).
- Reason: A table lets the data recipient delete each token when the consent ends. Collecting or showing the data needs neither the `sub` nor the ID token, so the data recipient does not store them.

### <a id="dr-0954"></a>DR-0954 A new connection replaces a connection that needs attention

- Kind: choice
- Basis: Step 3.3. The data holder does not support amending an authorisation ([data holder non-goals](../../dataholder/design/README.md#non-goals)). A connection that needs attention has no usable arrangement.
- Reason: The member connects again to see current data, so the old consent has no further use. Ending the old consent and deleting its data avoids two copies of the same accounts.

### <a id="dr-0955"></a>DR-0955 The API gives the URL of the authorisation endpoint

- Kind: choice
- Basis: Step 3.2. RFC 9126 says that the client sends the user agent to the authorisation endpoint, and it names no method ([RFC 9126, section 4][rfc9126-authorise]). The web app is a single-page application, and each of its API errors has a problem details body ([the problem details of each error](web-app.md#dr-0209)).
- Reason: A `fetch` call cannot follow a redirect to a different origin as a page navigation. A URL in a JSON body lets the web app open the bank's page, and lets each failure have a problem details body.

### <a id="dr-1205"></a>DR-1205 A replacement is a withdrawal on the dashboard

- Kind: choice
- Basis: Step 3.1. A consent expires only at the times that rule 4.14 lists, and a replacement is not one of them ([CDR Rules][cdr-rules], rule 4.14(1)). The member asks for the replacement in the web app, the online service that manages the consents ([CDR Rules][cdr-rules], rule 1.14(1)(a)). A withdrawal through that service counts as a withdrawal on the dashboard ([CDR Rules][cdr-rules], rule 4.13(1)(a)).
- Reason: Ending the old consent then has a basis in the rules. The member sees the consequences before acting, and the dashboard shows the old consent as withdrawn. The consent page lists only the consequences that apply to a connection that needs attention: its collection has already stopped, and the member is connecting the bank again.

[cdr-rules]: https://www.legislation.gov.au/F2020L00094/latest/text
[cds-authentication-flows]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#authentication-flows
[cds-participant-endpoints]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#participant-endpoints
[cds-request-object-dr]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#security-profile_request-object_data-recipient-software-products
[cds-scopes-and-claims]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#scopes-and-claims
[cds-sharing-duration]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#requesting-sharing-duration
[cds-tokens]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#tokens
[fapi-advanced-client-jarm]: https://openid.net/specs/openid-financial-api-part-2-1_0.html#jarm-response-mode
[jarm-query]: https://openid.net/specs/oauth-v2-jarm.html#section-2.3.1
[jarm-response]: https://openid.net/specs/oauth-v2-jarm.html#name-the-jwt-response-document
[rfc6749-code-reuse]: https://www.rfc-editor.org/rfc/rfc6749#section-10.5
[rfc9126-authorise]: https://www.rfc-editor.org/rfc/rfc9126#section-4
[rfc9126-errors]: https://www.rfc-editor.org/rfc/rfc9126#section-2.3
[rfc9700-csrf]: https://www.rfc-editor.org/rfc/rfc9700#section-4.7.1
[support-error-scenarios]: https://cdr-support.zendesk.com/hc/en-us/articles/5729181240591
