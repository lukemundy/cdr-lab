# Design system

The design system provides all lab web UIs with one set of design tokens, React components and a consumer pages stylesheet, together with the rules for using them. The UIs then look and behave the same, and a rule changes in one place. The UIs are operator consoles for desktop and consumer UIs for mobile. Each mock data holder and each data recipient is a different brand, so one set of components supports several brands ([ADR 0016][adr-0016]).

## Context

```mermaid
flowchart LR
  consoles["Operator consoles<br>[External system]"]
  consumer["Consumer UIs<br>[External system]"]
  design["Design system<br>[System]"]

  consoles -- "Use the tokens and components, compact density<br>Build-time import" --> design
  consumer -- "Use the tokens, components and consumer pages stylesheet, comfortable density<br>Build-time import" --> design

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class design system
  class consoles,consumer external
```

## Areas

| Area | File | Summary |
|---|---|---|
| Tokens and brands | [tokens-and-brands.md](tokens-and-brands.md) | Token tiers, colour roles and their contrast, scales, densities, brands, dark brands and fonts. |
| Layout | [layout.md](layout.md) | Console and shell layout, consumer UI layout, control size and supported browsers. |
| Components | [components.md](components.md) | Components that more than one UI uses, their states, and the rules for all components. |
| Forms and dialogs | [forms-and-dialogs.md](forms-and-dialogs.md) | Dialogs, form fields, forms, alerts and toasts. |
| Consumer pages | [consumer-pages.md](consumer-pages.md) | The consumer pages design guide: the visual pattern of each part of a page. |
| Accessibility | [accessibility.md](accessibility.md) | The accessibility level of each type of UI, the automated checks and the names of repeated links. |
| Content | [content.md](content.md) | Language, and the format of dates, times, amounts and identifiers. |
| Non-functional requirements | [non-functional-requirements.md](non-functional-requirements.md) | Supply chain, the single source of tokens and components, and each UI's third-party notices. |

## Library specifications

None.

## Goals

- The design tokens: tiers, colour roles and their contrast, densities, light and dark brands and fonts ([tokens and brands](tokens-and-brands.md)).
- The components that more than one UI uses, and their states ([components](components.md), [forms and dialogs](forms-and-dialogs.md)).
- The layout of consoles and consumer UIs, and the supported browsers ([layout](layout.md)).
- The design guide for the data holder's consumer pages ([consumer pages](consumer-pages.md)).
- The accessibility level of each type of UI, and the automated checks ([accessibility](accessibility.md)).
- Content rules: language, dates, times and amounts ([content](content.md)).

## Non-goals

- A light mode and a dark mode for one brand, and a UI that follows the browser's colour scheme. A brand can be a [dark brand](tokens-and-brands.md#ui-0037) ([ADR 0016][adr-0016]).
- The rules of each CDR flow, for example an authorisation, and the content of each page. The specification of the service that owns the flow defines them. The design system defines the components that the flows use.
- The rules of one UI, for example its brand or its pages. The specification of the service that owns the UI defines them.
- A component catalogue ([ADR 0016][adr-0016]).
- Manual screen-reader audits ([ADR 0016][adr-0016]).

## Withdrawn

None.

[adr-0016]: ../../../../docs/adr/0016-design-system-on-shadcn-base-ui-and-dtcg-tokens.md
