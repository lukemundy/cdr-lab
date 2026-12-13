# Web platform package

The web platform package is the shared code of the lab web UIs that read their data from a lab API: the two operator consoles, the online bank site and the data recipient's web app. It handles list state in the URL, the form values that a UI sends, read retries and errors, record actions in a console, and the result of an action on a consumer UI page. Each UI therefore behaves the same way, and each rule lives in one place. The [design system](../ui/design/README.md) defines the components and patterns that the package uses.

## Context

```mermaid
flowchart LR
  registerconsole["Register operator console<br>[External system]"]
  dataholderconsole["Data holder operator console<br>[External system]"]
  banksite["Online bank site<br>[External system]"]
  recipientapp["Data recipient web app<br>[External system]"]
  package["Web platform package<br>[System]"]
  design["Design system<br>[External system]"]

  registerconsole -- "Uses lists, form values, reads and actions<br>Build-time import" --> package
  dataholderconsole -- "Uses lists, form values, reads and actions<br>Build-time import" --> package
  banksite -- "Uses form values, reads and action results<br>Build-time import" --> package
  recipientapp -- "Uses reads and action results<br>Build-time import" --> package
  package -- "Uses components<br>Build-time import" --> design

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class package system
  class registerconsole,dataholderconsole,banksite,recipientapp,design external
```

## Library specifications

None.

## Goals

- One URL format for a list's filter, search, sort and page.
- One rule for white space in form values.
- One retry rule for a failed read, and one error text for a console's read failures.
- One behaviour for the refusal, result and refresh of a record action in a console.
- One behaviour for the result of an action that leads to a consumer UI page.

## Non-goals

- The components, dialogs, forms and their errors. The [design system](../ui/design/README.md) defines them.
- The rules of one UI, for example its lists, actions and forms. The specification of the service that owns the UI defines them.
- The history entry of a search. Each console's specification defines it.
- The package's test helpers, which define no UI behaviour.

## Lists in the URL

- <a id="wcon-0001"></a>**WCON-0001** A list's filter, search, sort and page are in the URL, when the list has them. For example, reloading a list shows the same filter, sort and page. ([Judgement: the state of a list is in the URL](#wcon-0020))
- <a id="wcon-0002"></a>**WCON-0002** A list's URL uses the console API's query names and values. For example, `?status=ACTIVE&q=bank&page=2`. ([Judgement: the state of a list is in the URL](#wcon-0020))
- <a id="wcon-0003"></a>**WCON-0003** A list's URL has no parameter for an empty value or for page 1. For example, the URL of the first page of a list without a search has no query. ([Judgement: the state of a list is in the URL](#wcon-0020))
- <a id="wcon-0004"></a>**WCON-0004** When the URL names no sort column, the list uses its default sort column. When the URL names no order, the sort is ascending. ([Judgement: the state of a list is in the URL](#wcon-0020))
- <a id="wcon-0005"></a>**WCON-0005** When a value in a list's URL is not valid, the UI ignores that value and shows the list. For example, a link with a status that the filter does not offer shows the list without a filter. ([Judgement: a value that is not valid in a link is ignored](#wcon-0021))
- <a id="wcon-0006"></a>**WCON-0006** Changing a list's filter, search or sort shows page 1. ([Judgement: a list change goes back to page 1](#wcon-0022))
- <a id="wcon-0007"></a>**WCON-0007** Each page of a list has 25 records. The URL has no page size. ([the default page size of a list](../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0015))

## Form values

- <a id="wcon-0008"></a>**WCON-0008** The UI trims the white space at the start and end of each form value. ([Judgement: the UI removes the white space at the ends of each value](#wcon-0023))
- <a id="wcon-0009"></a>**WCON-0009** For a text area with one value on each line, the UI trims the white space at the start and end of each line and ignores each empty line. For example, an empty last line produces no value. ([one text area with one value on each line](../ui/design/forms-and-dialogs.md#ui-0310); [Judgement: the UI removes the white space at the ends of each value](#wcon-0023))

## Reads and refusals

- <a id="wcon-0010"></a>**WCON-0010** When a read fails with a status of 500 or more, or with no response, the UI retries it up to 2 times. ([Judgement: only a read that fails on the server or the network is tried again](#wcon-0024))
- <a id="wcon-0011"></a>**WCON-0011** When the service refuses a read with a status below 500, the UI does not retry it. ([Judgement: only a read that fails on the server or the network is tried again](#wcon-0024))
- <a id="wcon-0027"></a>**WCON-0027** When a read fails without problem details, the error state shows the title and detail that the UI supplies for that failure. For example, the online bank site supplies text written for a customer. ([the error state](../ui/design/components.md#ui-0276); [Judgement: each UI supplies its own read failure text](#wcon-0028))
- <a id="wcon-0012"></a>**WCON-0012** In a console, when a read fails without problem details, the error state has the title `The console can't load data from {service}` and the detail `Check that {service} is running, then try again.`, with the name of the service in a sentence. For example, the title is "The console can't load data from the Register". ([the error state](../ui/design/components.md#ui-0276); [Judgement: a read failure with no problem details names the service](#wcon-0025))
- <a id="wcon-0013"></a>**WCON-0013** The UI takes field errors only from a problem of the field-errors type. A refusal with any other problem appears in the form's error summary. ([the field-errors problem type](../../../pkg/platform/problem/DESIGN.md#prob-0002); [the error of the form in the error summary](../ui/design/forms-and-dialogs.md#ui-0329))

## Actions of a record

These rules apply to the operator consoles. Each console's specification defines its actions.

- <a id="wcon-0014"></a>**WCON-0014** When the service refuses an action, the console shows the problem's `detail` in the action's dialog or form. For example, a stale version shows its `detail` in the confirmation dialog. ([WCAG 2.2, SC 3.3.1][wcag-3-3-1])
- <a id="wcon-0015"></a>**WCON-0015** After an action, even a refused one, each view shows the current state without a page reload. For example, after a refused close of an account that another tab closed, the detail shows the account as closed. ([Judgement: each view gets the current state after a refusal](#wcon-0026))
- <a id="wcon-0016"></a>**WCON-0016** The console shows the result of a successful action in a toast. The view also shows the new state, so the toast is never the only place the result appears. ([WCAG 2.2, SC 4.1.3][wcag-4-1-3]; [a toast is never the only place of its information](../ui/design/forms-and-dialogs.md#ui-0339))
- <a id="wcon-0017"></a>**WCON-0017** When the refresh after a refused action removes the action, the action's dialog stays as it was when it opened, with the problem, until the lab operator closes it. ([the dialog stays open after a failure](../ui/design/forms-and-dialogs.md#ui-0299))
- <a id="wcon-0018"></a>**WCON-0018** When the action no longer exists after a confirmed action, focus moves to the record's action group. ([the focus when the control that opened a dialog does not exist](../ui/design/forms-and-dialogs.md#ui-0292))

## The result of an action on a page

These rules apply to the consumer UIs: the online bank site and the data recipient's web app. Each UI's specification defines its actions and the text of each result.

- <a id="wcon-0029"></a>**WCON-0029** When an action leads to a page that shows its result, the page heading takes focus and a status message under the heading states the result. A page that the member opens another way shows no status message. ([WCAG 2.2, SC 4.1.3][wcag-4-1-3]; [the focus when the control that opened a dialog does not exist](../ui/design/forms-and-dialogs.md#ui-0292))

## Judgements

### <a id="wcon-0020"></a>WCON-0020 The state of a list is in the URL

- Kind: choice
- Basis: Step 3.3. The CDS and the ACCC define no rule for a lab UI.
- Reason: The user can share a view, or return to it, by its URL. The console API's query names and values give the URL and the request one format. Leaving defaults out of the URL gives each view one URL.

### <a id="wcon-0021"></a>WCON-0021 A value that is not valid in a link is ignored

- Kind: choice
- Basis: Step 3.3. The CDS and the ACCC define no rule for a lab UI.
- Reason: A link that a user edited, or an old link after a UI change, still shows a list. An error page for a bad value in a link does not help the user.

### <a id="wcon-0022"></a>WCON-0022 A list change goes back to page 1

- Kind: choice
- Basis: Step 3.3. The CDS and the ACCC define no rule for a lab UI.
- Reason: The earlier page number can be past the end of the changed list. Page 1 shows the first records of the new result.

### <a id="wcon-0023"></a>WCON-0023 The UI removes the white space at the ends of each value

- Kind: choice
- Basis: Step 3.3. The CDS and the ACCC define no rule for a lab UI.
- Reason: A pasted value often has stray white space or an empty last line. A space at the end of a URI or an identifier is never intended. This is not a service rule, and the service still validates each value.

### <a id="wcon-0024"></a>WCON-0024 Only a read that fails on the server or the network is tried again

- Kind: choice
- Basis: Step 3.2. A read is a `GET`, which is idempotent ([RFC 9110, section 9.2.2][rfc9110-idempotent]).
- Reason: A short service or network failure can clear before the next request. A refusal gets the same answer again. Two retries limit the wait before the error state appears.

### <a id="wcon-0025"></a>WCON-0025 A read failure with no problem details names the service

- Kind: choice
- Basis: Step 3.3. The design system defines the error state of a problem, but not the text for a failure without a problem ([the error state](../ui/design/components.md#ui-0276)).
- Reason: In the lab, the most likely cause of a failure with no response is a service that is not running. The text names the service, so the user knows which one to start.

### <a id="wcon-0026"></a>WCON-0026 Each view gets the current state after a refusal

- Kind: choice
- Basis: Step 3.3. The CDS and the ACCC define no rule for a lab operator's tool.
- Reason: A refusal often means that the view is out of date. For example, a stale version means that another tab changed the record.

### <a id="wcon-0028"></a>WCON-0028 Each UI supplies its own read failure text

- Kind: choice
- Basis: Step 3.3. The design system defines the error state of a problem, but not the text for a failure without a problem ([the error state](../ui/design/components.md#ui-0276)).
- Reason: A console's lab operator can start a service, but an online bank site customer cannot, so each UI supplies text for its own user.

## Withdrawn

None.

[rfc9110-idempotent]: https://www.rfc-editor.org/rfc/rfc9110#name-idempotent-methods
[wcag-3-3-1]: https://www.w3.org/TR/WCAG22/#error-identification
[wcag-4-1-3]: https://www.w3.org/TR/WCAG22/#status-messages
