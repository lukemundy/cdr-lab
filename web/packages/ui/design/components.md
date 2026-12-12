# Design system: Components

This area defines the components that more than one UI uses, their states, and the rules for all components. [Forms and dialogs](forms-and-dialogs.md) defines form and dialog components. [Consumer pages](consumer-pages.md) defines the parts of a consumer page.

## Component set

- <a id="ui-0200"></a>**UI-0200** The design system provides each component that more than one UI uses. A UI does not build its own version of a component that the design system provides. ([Judgement: one design system (ADR 0016)][adr-0016])

## Rules for all components

- <a id="ui-0201"></a>**UI-0201** Each component works with only a keyboard. ([WCAG 2.2, SC 2.1.1][wcag-2-1-1])
- <a id="ui-0202"></a>**UI-0202** Each component has a visible focus indicator. ([WCAG 2.2, SC 2.4.7][wcag-2-4-7])
- <a id="ui-0203"></a>**UI-0203** The focus indicator is an outline of 2 CSS px in the focus ring role, with an offset. ([WCAG 2.2, SC 2.4.7][wcag-2-4-7]; [Judgement: an outline for the focus indicator, wider on the consumer pages](#ui-0278))
- <a id="ui-0204"></a>**UI-0204** No component depends on a drag. ([WCAG 2.2, SC 2.5.7][wcag-2-5-7])
- <a id="ui-0205"></a>**UI-0205** No component uses colour alone to convey information. ([WCAG 2.2, SC 1.4.1][wcag-1-4-1])
- <a id="ui-0206"></a>**UI-0206** When the user asks for reduced motion (`prefers-reduced-motion`), a component that normally moves does not move. ([WCAG 2.2, SC 2.3.3][wcag-2-3-3]; [Judgement: no motion for reduced motion](#ui-0279))
- <a id="ui-0207"></a>**UI-0207** Each input, and each control with a border, uses the strong border. ([the boundary of a control](tokens-and-brands.md#ui-0019); [WCAG 2.2, SC 1.4.11][wcag-1-4-11])
- <a id="ui-0208"></a>**UI-0208** A component renders no `<style>` element and no `<script>` element. ([the CSP of each web UI][cnsl-csp])
- <a id="ui-0209"></a>**UI-0209** A component sets no `style` attribute from a string, and assigns no HTML string. ([the CSP of each web UI][cnsl-csp])
- <a id="ui-0210"></a>**UI-0210** A component can set a style through the CSSOM, because the CSP does not restrict it. For example, the React `style` prop sets a style through the CSSOM. ([MDN: style-src][mdn-style-src])
- <a id="ui-0211"></a>**UI-0211** Each component works without a CSP violation or a Trusted Types violation under each web UI's CSP. ([the CSP of each web UI][cnsl-csp])

## Shell and page header

- <a id="ui-0212"></a>**UI-0212** The app shell has a side navigation, a header and a main area, with [the console shell colours](layout.md#ui-0073). ([the structure of a console](layout.md#ui-0071))
- <a id="ui-0213"></a>**UI-0213** The side navigation marks the current page. ([Judgement: the same side navigation, header and main area in each console](layout.md#ui-0107))
- <a id="ui-0214"></a>**UI-0214** A side navigation item can have an icon. ([Judgement: decorative icons before the text of links and buttons](#ui-0284))
- <a id="ui-0215"></a>**UI-0215** The app shell header shows the UI's name as text, or a logo with the name as its text alternative. ([WCAG 2.2, SC 1.1.1][wcag-1-1-1])
- <a id="ui-0216"></a>**UI-0216** The app shell header can show a label on the brand colour. For example, "Operator console". ([Judgement: the same side navigation, header and main area in each console](layout.md#ui-0107))
- <a id="ui-0217"></a>**UI-0217** The app shell has a "skip to content" link. ([WCAG 2.2, SC 2.4.1][wcag-2-4-1])
- <a id="ui-0218"></a>**UI-0218** The page header has a title, an optional description and actions, in [the page header band](layout.md#ui-0079). ([Judgement: the same side navigation, header and main area in each console](layout.md#ui-0107))
- <a id="ui-0219"></a>**UI-0219** When the UI requests it, focus moves to the page header's title when the page appears. For example, focus moves to the title after a form redirects the user to the page. ([WCAG 2.2, SC 2.4.3][wcag-2-4-3])

## Buttons and links

- <a id="ui-0220"></a>**UI-0220** A button has one of these variants. ([Judgement: one design system (ADR 0016)][adr-0016])
  - primary
  - secondary
  - danger
  - quiet
- <a id="ui-0221"></a>**UI-0221** A button can be disabled or busy, and a screen reader announces both states. ([WCAG 2.2, SC 4.1.2][wcag-4-1-2])
- <a id="ui-0222"></a>**UI-0222** A button can have an icon before its text. On a busy button, the busy indicator replaces the icon. ([Judgement: decorative icons before the text of links and buttons](#ui-0284))
- <a id="ui-0223"></a>**UI-0223** An enabled button shows the pointer cursor, including the button of a collapsible card. ([Judgement: the pointer cursor on an enabled button](#ui-0283))
- <a id="ui-0224"></a>**UI-0224** A card's button has a hover background. ([Judgement: the pointer cursor on an enabled button](#ui-0283))
- <a id="ui-0225"></a>**UI-0225** A link is visibly different from text, even without colour. ([WCAG 2.2, SC 1.4.1][wcag-1-4-1])
- <a id="ui-0226"></a>**UI-0226** A link can have an icon before its text. Only the link's text is underlined. ([Judgement: decorative icons before the text of links and buttons](#ui-0284))
- <a id="ui-0227"></a>**UI-0227** A link never looks like a button. ([Judgement: links in the title bar and buttons in an action row](#ui-0280))
- <a id="ui-0228"></a>**UI-0228** A link or button for an action has an icon before its text and keeps its text. ([Judgement: decorative icons before the text of links and buttons](#ui-0284))
- <a id="ui-0229"></a>**UI-0229** Each type of action has one icon in all UIs, and the UI supplies it. ([Judgement: decorative icons before the text of links and buttons](#ui-0284))
- <a id="ui-0230"></a>**UI-0230** Assistive technology does not announce the icon of a link, a button or a side navigation item. ([WCAG 2.2, SC 1.1.1][wcag-1-1-1]; [Judgement: decorative icons before the text of links and buttons](#ui-0284))

## Records

- <a id="ui-0231"></a>**UI-0231** A section is a region of a page with a heading, optional links directly after the heading, and an optional description. ([WCAG 2.2, SC 1.3.1][wcag-1-3-1]; [SC 2.4.6][wcag-2-4-6])
- <a id="ui-0232"></a>**UI-0232** A section's links go to pages for the section's record. For example, a link goes to the record's form. ([Judgement: links in the title bar and buttons in an action row](#ui-0280))
- <a id="ui-0233"></a>**UI-0233** A section's heading level follows the page structure. Sections can nest. ([WCAG 2.2, SC 1.3.1][wcag-1-3-1])
- <a id="ui-0234"></a>**UI-0234** A section of one record is a card. A card has a border and a title bar with the heading and links. ([GOV.UK Design System: Summary list, summary cards][govuk-summary-card]; [Judgement: a card for the section of one record, at most two levels deep](#ui-0281))
- <a id="ui-0235"></a>**UI-0235** A card in a card has a different background. ([Judgement: a card for the section of one record, at most two levels deep](#ui-0281))
- <a id="ui-0236"></a>**UI-0236** A section for a group of records has no card, and its heading has more space above it. ([Judgement: a card for the section of one record, at most two levels deep](#ui-0281))
- <a id="ui-0237"></a>**UI-0237** A page has at most two levels of cards. ([Judgement: a card for the section of one record, at most two levels deep](#ui-0281))
- <a id="ui-0238"></a>**UI-0238** A card can collapse to its title bar. The card's heading then contains a button that exposes the expanded state. ([WAI-ARIA APG: Disclosure][apg-disclosure]; [Judgement: a card can collapse to its title bar, which shows the status](#ui-0282))
- <a id="ui-0239"></a>**UI-0239** A collapsible card's title bar shows its record's status and its links. ([Judgement: a card can collapse to its title bar, which shows the status](#ui-0282))
- <a id="ui-0240"></a>**UI-0240** A card's collapsed content is `hidden="until-found"`, so that a find-in-page search opens the card. ([HTML: the hidden attribute][html-hidden])
- <a id="ui-0241"></a>**UI-0241** The UI specifies which cards start collapsed. The card for the page's own record never collapses. ([Judgement: a card can collapse to its title bar, which shows the status](#ui-0282))
- <a id="ui-0242"></a>**UI-0242** When a form sends the user back to the page, the card for the record that the form changed or added is open, as are the cards around it. ([Judgement: a card can collapse to its title bar, which shows the status](#ui-0282))
- <a id="ui-0243"></a>**UI-0243** Reloading the page does not preserve the cards' open state. ([Judgement: a card can collapse to its title bar, which shows the status](#ui-0282))
- <a id="ui-0244"></a>**UI-0244** A section of a group can have "Show all" and "Hide all" buttons at its heading. They open or close each card in the group, including cards in a nested group. ([Judgement: a card can collapse to its title bar, which shows the status](#ui-0282))
- <a id="ui-0245"></a>**UI-0245** The accessible names of "Show all" and "Hide all" state what they open or close. For example, "Show all software products of Mock Budget". ([WCAG 2.2, SC 2.4.6][wcag-2-4-6])
- <a id="ui-0246"></a>**UI-0246** The buttons that act on one record are in one action row, after the record's details and before its child records. ([Judgement: links in the title bar and buttons in an action row](#ui-0280))
- <a id="ui-0247"></a>**UI-0247** A description list shows a record's key-value details as an HTML description list (`dl`), so that each value is connected to its term. ([WCAG 2.2, SC 1.3.1][wcag-1-3-1])
- <a id="ui-0248"></a>**UI-0248** A description list value can be a list of values. ([WCAG 2.2, SC 1.3.1][wcag-1-3-1])
- <a id="ui-0249"></a>**UI-0249** An empty description list value shows the text "Not set". ([Judgement: the text "Not set" for an empty value in a description list](#ui-0288))
- <a id="ui-0250"></a>**UI-0250** When no value is a normal state, an empty list of values can show a different text. For example, "None". ([Judgement: the text "Not set" for an empty value in a description list](#ui-0288))
- <a id="ui-0251"></a>**UI-0251** A long description list value wraps, so that the page does not scroll horizontally. For example, a URI or a thumbprint wraps. ([WCAG 2.2, SC 1.4.10][wcag-1-4-10])
- <a id="ui-0252"></a>**UI-0252** A timeline shows a record's events as an ordered list (`ol`), newest first. ([WCAG 2.2, SC 1.3.1][wcag-1-3-1])
- <a id="ui-0253"></a>**UI-0253** Each timeline event shows its time in a `time` element, with the ISO 8601 UTC value in `datetime`. ([HTML: the time element][html-time])
- <a id="ui-0254"></a>**UI-0254** Each timeline event has a title and optional details. ([WCAG 2.2, SC 1.3.1][wcag-1-3-1])
- <a id="ui-0255"></a>**UI-0255** A timeline has pagination below the list, and [the empty, loading and error states](#ui-0275). ([Judgement: only Previous and Next buttons for pagination](#ui-0286))

## Identifiers

- <a id="ui-0256"></a>**UI-0256** A copy button copies an identifier and announces the result. ([WCAG 2.2, SC 4.1.3][wcag-4-1-3])
- <a id="ui-0257"></a>**UI-0257** The identifier component shows an identifier as [identifiers in full](content.md#ui-0162) specifies. ([Judgement: one identifier component in the design system](#ui-0289))
- <a id="ui-0258"></a>**UI-0258** The identifier component can show the identifier in its usual format, and the copy button then copies the unformatted identifier. For example, a BSB shows in two groups of three digits. ([Judgement: one identifier component in the design system](#ui-0289))
- <a id="ui-0259"></a>**UI-0259** An identifier wraps in a description list. A table column can keep it on one line. ([WCAG 2.2, SC 1.4.10][wcag-1-4-10])

## Lists

- <a id="ui-0260"></a>**UI-0260** A data table has column headers. ([WCAG 2.2, SC 1.3.1][wcag-1-3-1])
- <a id="ui-0261"></a>**UI-0261** A data table has row selection only when an action requires it. ([Judgement: one design system (ADR 0016)][adr-0016])
- <a id="ui-0262"></a>**UI-0262** A data table has pagination below the table, and [the empty, loading and error states](#ui-0275). ([Judgement: only Previous and Next buttons for pagination](#ui-0286))
- <a id="ui-0263"></a>**UI-0263** A data table column is sortable only when the server can sort it. ([WAI-ARIA APG: Sortable Table][apg-sortable-table]; [Judgement: sort only on server columns, with aria-sort and a status message](#ui-0287))
- <a id="ui-0264"></a>**UI-0264** A sort button sorts an unsorted column ascending and reverses a sorted column. ([WAI-ARIA APG: Sortable Table][apg-sortable-table])
- <a id="ui-0265"></a>**UI-0265** The sorted column has `aria-sort`, and a status message announces the sort. ([WAI-ARIA APG: Sortable Table][apg-sortable-table]; [WCAG 2.2, SC 4.1.3][wcag-4-1-3]; [Judgement: sort only on server columns, with aria-sort and a status message](#ui-0287))
- <a id="ui-0266"></a>**UI-0266** Pagination has a Previous button and a Next button. It has no page number list and no page-size control. ([Judgement: only Previous and Next buttons for pagination](#ui-0286))
- <a id="ui-0267"></a>**UI-0267** Pagination shows the text "Page X of Y" and the number of records, each as a status message. ([WCAG 2.2, SC 4.1.3][wcag-4-1-3]; [Judgement: only Previous and Next buttons for pagination](#ui-0286))
- <a id="ui-0268"></a>**UI-0268** A status badge's text is always visible. Colour only reinforces it. ([WCAG 2.2, SC 1.4.1][wcag-1-4-1])
- <a id="ui-0269"></a>**UI-0269** A filter bar has an optional search field and a list's filters. Each filter has a visible label. ([WCAG 2.2, SC 3.3.2][wcag-3-3-2])
- <a id="ui-0270"></a>**UI-0270** A filter is a native `select` element. ([Judgement: a delayed search, a clear button and native select filters](#ui-0285))
- <a id="ui-0271"></a>**UI-0271** The search applies 300 ms after the last text change, or immediately on the Enter key. ([Judgement: a delayed search, a clear button and native select filters](#ui-0285))
- <a id="ui-0272"></a>**UI-0272** When the search field has text, it shows a "Clear search" button. The button empties the field, applies the empty search immediately and moves focus to the field. ([Judgement: a delayed search, a clear button and native select filters](#ui-0285))
- <a id="ui-0273"></a>**UI-0273** Focus stays in the search field while the list changes. ([WCAG 2.2, SC 3.2.2][wcag-3-2-2]; [Judgement: a delayed search, a clear button and native select filters](#ui-0285))
- <a id="ui-0274"></a>**UI-0274** A filter applies when its value changes. ([WCAG 2.2, SC 3.2.2][wcag-3-2-2]; [Judgement: a delayed search, a clear button and native select filters](#ui-0285))

## States

- <a id="ui-0275"></a>**UI-0275** The empty, loading and error states each have one pattern, which every view uses. ([Judgement: one design system (ADR 0016)][adr-0016])
- <a id="ui-0276"></a>**UI-0276** The error state shows the `title` and `detail` of a problem details response. ([RFC 9457, section 3.1][rfc9457-3-1])

## Judgements

### <a id="ui-0278"></a>UI-0278 An outline for the focus indicator, wider on the consumer pages

- Kind: choice
- Basis: Step 3.2. Forced-colours mode removes a box shadow, but it keeps an outline ([MDN: forced-colors][mdn-forced-colors]).
- Reason: An outline keeps the focus visible in forced-colours mode. Consumers more often use a touch screen or a small screen, so [the consumer pages](consumer-pages.md#ui-0389) use a wider outline.

### <a id="ui-0279"></a>UI-0279 No motion for reduced motion

- Kind: choice
- Basis: Step 3.2. SC 2.3.3 is a Level AAA criterion ([WCAG 2.2, SC 2.3.3][wcag-2-3-3]).
- Reason: The motion durations are tokens, so this rule is free.

### <a id="ui-0280"></a>UI-0280 Links in the title bar and buttons in an action row

- Kind: choice
- Basis: Step 3.3. No source says where a record's controls go.
- Reason: Links and buttons in one row looked the same. In two places, the user can see which controls go to a page and which change the record, and reads the details before any action. A link with the look of a button announces "link", but does not activate with the Space key.

### <a id="ui-0281"></a>UI-0281 A card for the section of one record, at most two levels deep

- Kind: choice
- Basis: Step 3.2. A border around a record groups its content ([Nielsen Norman Group: Common region][nng-common-region]).
- Reason: Sections with only headings and equal spacing did not show where a record starts and ends. More than two levels of cards add borders without adding information.

### <a id="ui-0282"></a>UI-0282 A card can collapse to its title bar, which shows the status

- Kind: choice
- Basis: Step 3.2. The disclosure pattern puts the button in the heading ([WAI-ARIA APG: Disclosure][apg-disclosure]).
- Reason: A record with many child records makes a long page, and the lab operator usually wants one record, so the status in the title bar keeps the most important fact visible. The links stay outside the button, because a link in a `summary` is a control in a control. "Show all" and "Hide all" are buttons, because they change the view and do not act on a record.

### <a id="ui-0283"></a>UI-0283 The pointer cursor on an enabled button

- Kind: choice
- Basis: Step 3.3. Browsers default to the arrow cursor for a button.
- Reason: With the arrow cursor, the user could not tell where to click to open a card. A link already shows the pointer cursor.

### <a id="ui-0284"></a>UI-0284 Decorative icons before the text of links and buttons

- Kind: choice
- Basis: Step 3.2. A decorative image needs no text alternative ([WCAG 2.2, SC 1.1.1][wcag-1-1-1]).
- Reason: An icon helps the user find a control again. An action icon, for example for a revocation, has no meaning that all users know, so the text conveys the meaning.

### <a id="ui-0285"></a>UI-0285 A delayed search, a clear button and native select filters

- Kind: choice
- Basis: Step 3.2. A change to the list is a change of content, not of context ([WCAG 2.2, SC 3.2.2][wcag-3-2-2]), and the status message of the pagination announces the result ([SC 4.1.3][wcag-4-1-3]).
- Reason: The delay runs one search for each pause in typing, not one for each key. The clear button replaces the browser's cancel button, which only some browsers show. A native select needs no popover and has the browser's keyboard support.

### <a id="ui-0286"></a>UI-0286 Only Previous and Next buttons for pagination

- Kind: choice
- Basis: Step 3.3. No source defines pagination controls for a list.
- Reason: The consoles show short lists, and two buttons are the simplest control that works with a keyboard. Status messages announce each page change and the result of each search or filter ([WCAG 2.2, SC 4.1.3][wcag-4-1-3]).

### <a id="ui-0287"></a>UI-0287 Sort only on server columns, with aria-sort and a status message

- Kind: choice
- Basis: Step 3.2. The sort pattern of the [WAI-ARIA APG: Sortable Table][apg-sortable-table].
- Reason: Screen readers do not always announce a change to `aria-sort`, so a status message announces the sort as well. The server always sorts the list, so a column has no unsorted state after a sort.

### <a id="ui-0288"></a>UI-0288 The text "Not set" for an empty value in a description list

- Kind: choice
- Basis: Step 3.3. No source defines the text for an empty value.
- Reason: The term stays in the list, so that the user sees that a field has no value, and an empty value is silent for a screen-reader user. "Not set" says that a value is missing, which is wrong for a list that is empty by design. For example, the accounts of an authorisation with no `bank:` scope.

### <a id="ui-0289"></a>UI-0289 One identifier component in the design system

- Kind: choice
- Basis: Step 3.3. No source defines the components of a design system.
- Reason: Each list and each detail view shows identifiers. The design system provides one version, not one for each view.

[adr-0016]: ../../../../docs/adr/0016-design-system-on-shadcn-base-ui-and-dtcg-tokens.md
[cnsl-csp]: ../../../../pkg/platform/consolehttp/DESIGN.md#cnsl-0007
[apg-disclosure]: https://www.w3.org/WAI/ARIA/apg/patterns/disclosure/
[apg-sortable-table]: https://www.w3.org/WAI/ARIA/apg/patterns/table/examples/sortable-table/
[govuk-summary-card]: https://design-system.service.gov.uk/components/summary-list/#summary-cards
[html-hidden]: https://html.spec.whatwg.org/multipage/interaction.html#the-hidden-attribute
[html-time]: https://html.spec.whatwg.org/multipage/text-level-semantics.html#the-time-element
[mdn-forced-colors]: https://developer.mozilla.org/en-US/docs/Web/CSS/@media/forced-colors
[mdn-style-src]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy/style-src
[nng-common-region]: https://www.nngroup.com/articles/common-region/
[rfc9457-3-1]: https://www.rfc-editor.org/rfc/rfc9457#section-3.1
[wcag-1-1-1]: https://www.w3.org/TR/WCAG22/#non-text-content
[wcag-1-3-1]: https://www.w3.org/TR/WCAG22/#info-and-relationships
[wcag-1-4-1]: https://www.w3.org/TR/WCAG22/#use-of-color
[wcag-1-4-10]: https://www.w3.org/TR/WCAG22/#reflow
[wcag-1-4-11]: https://www.w3.org/TR/WCAG22/#non-text-contrast
[wcag-2-1-1]: https://www.w3.org/TR/WCAG22/#keyboard
[wcag-2-3-3]: https://www.w3.org/TR/WCAG22/#animation-from-interactions
[wcag-2-4-1]: https://www.w3.org/TR/WCAG22/#bypass-blocks
[wcag-2-4-3]: https://www.w3.org/TR/WCAG22/#focus-order
[wcag-2-4-6]: https://www.w3.org/TR/WCAG22/#headings-and-labels
[wcag-2-4-7]: https://www.w3.org/TR/WCAG22/#focus-visible
[wcag-2-5-7]: https://www.w3.org/TR/WCAG22/#dragging-movements
[wcag-3-2-2]: https://www.w3.org/TR/WCAG22/#on-input
[wcag-3-3-2]: https://www.w3.org/TR/WCAG22/#labels-or-instructions
[wcag-4-1-2]: https://www.w3.org/TR/WCAG22/#name-role-value
[wcag-4-1-3]: https://www.w3.org/TR/WCAG22/#status-messages
