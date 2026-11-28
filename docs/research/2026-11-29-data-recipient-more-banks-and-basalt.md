# Data recipient, milestone 3: more banks and the brand `basalt` research

- Research date: 2026-11-29
- Applies to: CDS 1.36.0, OpenID Connect Core 1.0, WCAG 2.2, CSS Color Adjustment Module Level 1, CDR Rules Compilation No. 10 (F2025C00572)
- File and line references are to the repository on the research date.
- Purpose: the facts for milestone 3 of the project "A consumer can connect their bank accounts to a mock data recipient in the lab" (P-CDR-13): "A consumer connects more banks after the onboarding, in the `sorrel` and the `basalt` brands." The project acceptance criteria for this milestone: each text and UI colour pair of the dark theme passes the WCAG 2.2 AA contrast checks of the design system; the conformance suite tests the data recipient as a participant; the two brands run at the same time in one lab, and each shows its own name, logo and colours. The requirements PR resolves the decisions in section 7.
- Related notes: [Data recipient: sign-up and sign-in](2026-11-28-data-recipient-sign-up.md), [Data recipient: connect a bank](2026-11-29-data-recipient-connect-a-bank.md), [Four preset banks in the lab](2026-11-02-four-preset-banks-in-the-lab.md), [Preset bank brands: design](2026-11-01-preset-bank-brand-design.md), [Branded emails and operator console](2026-11-02-branded-emails-and-console.md).

Check the sources again before you depend on a fact.

## Legend

- **Fact**: a source or the code says it. Each fact has a citation.
- **Analysis**, **Option** and **Recommendation**: our interpretation for the requirements step. They are not facts and not legal advice.

## Primary sources

| ID | Source | URL |
|---|---|---|
| S1 | CDS 1.36.0: Security Profile (Identifiers and Subject Types, JSON Web Key Set endpoint, CDR Arrangement Revocation endpoint, Client Authentication, Client Registration), Register API schemas (git tag `v1.36.0`, `slate/source/includes/`) | https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/ |
| S2 | OpenID Connect Core 1.0, section 8.1 (Pairwise Identifier Algorithm) | https://openid.net/specs/openid-connect-core-1_0.html#PairwiseAlg |
| S3 | WCAG 2.2: SC 1.4.1, 1.4.3, 1.4.11, 2.4.7 | https://www.w3.org/TR/WCAG22/ |
| S4 | CSS Color Adjustment Module Level 1, the `color-scheme` property | https://www.w3.org/TR/css-color-adjust-1/#color-scheme-prop |
| S5 | Litmus, "The Ultimate Guide to Dark Mode for Email Marketers" | https://www.litmus.com/blog/the-ultimate-guide-to-dark-mode-for-email-marketers |
| S6 | CDR Rules: rules 1.8, 4.11, 4.12 | https://www.legislation.gov.au/F2020L00094/latest/text |
| S7 | Unsplash License | https://unsplash.com/license |
| S8 | Tailwind CSS v4: Dark mode | https://tailwindcss.com/docs/dark-mode |
| S9 | npm registry: `@fontsource-variable/space-grotesk`, `/sora`, `/manrope` (latest versions on the research date) | https://registry.npmjs.org/ |

## 1. A dark theme in the design system

### Facts: how the tokens work now

- The tokens are DTCG 2025.10 files. `web/packages/tokens/tokens/resolver.json` has one set `base` (primitive and base tokens) and two modifiers: `brand`, with the one context `lab`, and `density`, with `compact` and `comfortable`. The resolution order is base, brand, density.
- Terrazzo builds `tokens.css`. The permutation `{}` gives `:root`, and the permutation `density: comfortable` gives `[data-density="comfortable"]` (`web/packages/tokens/terrazzo.config.ts:12-22`). The lint rules require OKLCH values in the sRGB gamut (`terrazzo.config.ts:27-32`).
- Each token is a CSS custom property `--ds-*`. `theme.css` maps each colour role to a Tailwind colour, and `--color-*: initial` removes the Tailwind palette (`web/packages/tokens/src/theme.css:1-4`). Thus a component cannot use a raw colour such as `bg-white`.
- A brand directory has a `tokens.json` with literal values for each colour role, the body and heading fonts and the radius ([BRAND-0001](../../pkg/platform/branddir/DESIGN.md#brand-0001), [BRAND-0008](../../pkg/platform/branddir/DESIGN.md#brand-0008)). The service serves them as a stylesheet under `:root:root` ([BRAND-0023](../../pkg/platform/branddir/DESIGN.md#brand-0023), `pkg/platform/branddir/handler.go:44-49`). The contract is strict and has no format version ([BRAND-0009](../../pkg/platform/branddir/DESIGN.md#brand-0009), [BRAND-0010](../../pkg/platform/branddir/DESIGN.md#brand-0010)).
- A brand can change only the colour roles, the fonts, the radius and the logo ([UI-0031](../../web/packages/ui/design/tokens-and-brands.md#ui-0031)). The elevation shadows are in the base set, not in the brand (`web/packages/tokens/tokens/base.json:165`). Their colour is `oklch(0.15 0.01 260 / 0.08)` (`web/packages/tokens/tokens/primitive.json:184-190`).
- ADR 0016 says: "The UIs have a light theme only. The semantic tier lets a later change add a dark theme as a second modifier." Its consequences say: "A dark theme later needs a second set of semantic values and a contrast check for each brand." ([ADR 0016](../adr/0016-design-system-on-shadcn-base-ui-and-dtcg-tokens.md), Decision and Consequences)
- The repository has no `color-scheme` declaration and no `dark:` class in `web/packages/ui/src` or `web/apps/*/src` (search on the research date).
- In Tailwind CSS v4, the `dark:` variant uses the `prefers-color-scheme` media feature by default (S8).
- The `color-scheme` property tells the browser which colour schemes an element supports. The browser then uses that scheme for the native parts of the page, for example form controls and scroll bars (S4).
- The choice card of a consumer page is a native checkbox ([UI-0381](../../web/packages/ui/design/consumer-pages.md#ui-0381)). The focus indicator is an outline of 2 CSS px in the focus ring role, with an offset ([UI-0203](../../web/packages/ui/design/components.md#ui-0203)). A link has an underline ([UI-0226](../../web/packages/ui/design/components.md#ui-0226)).

### Facts: the contrast checks now

- [UI-0013](../../web/packages/ui/design/tokens-and-brands.md#ui-0013) (4.5:1 for each text role on each background role), [UI-0014](../../web/packages/ui/design/tokens-and-brands.md#ui-0014) (3:1 for the focus ring and the strong border) and [UI-0015](../../web/packages/ui/design/tokens-and-brands.md#ui-0015) (text on the primary action and its states) apply to each brand. They come from WCAG 2.2 SC 1.4.3 and SC 1.4.11 (S3).
- `web/packages/tokens/src/contrast.ts` gives the pairs. `web/packages/tokens/src/presets.node.test.ts` reads each directory in `services/dataholder/brands/` and `services/datarecipient/brands/` and checks each pair with the literal values of its `tokens.json`. Thus a new preset directory `basalt` gets the checks with no change to the test.
- The pairs do not depend on light or dark. Each pair is a foreground role on a background role, with a minimum.
- The axe-core checks run on each page of each UI ([UI-0114](../../web/packages/ui/design/accessibility.md#ui-0114)). They check the contrast of the rendered text, so a component with a colour that ignores the brand fails on a dark page.

### Facts: other parts that a dark brand touches

- The logo of a brand must be legible on its brand colour and on white, "because the Register gives the same file to data recipients" ([UI-0363](../../web/packages/ui/design/consumer-pages.md#ui-0363), [DR-0116](../../services/datarecipient/design/brand.md#dr-0116), [BRAND-0002](../../pkg/platform/branddir/DESIGN.md#brand-0002)).
- The data holder authorisation pages show only the brand name and the initial of the data recipient, not its logo or its colours ([UI-0365](../../web/packages/ui/design/consumer-pages.md#ui-0365), [DH-0802](../../services/dataholder/design/authorisation.md#dh-0802)).
- The data holder email reads seven roles of its brand: brand, page, surface, border, fg, heading and fg-muted (`services/dataholder/internal/adapter/smtpmail/smtpmail.go:47-60`). The HTML has inline sRGB hex values and no `color-scheme` meta element (`services/dataholder/internal/adapter/smtpmail/templates/otp.html:1-20`). The data recipient email follows the patterns of that email ([DR-0504](../../services/datarecipient/design/email.md#dr-0504), [DR-0505](../../services/datarecipient/design/email.md#dr-0505)). The data recipient has no email code yet (`services/datarecipient/internal/` has only `branddir`, `webapp`, `migrations` and `root`).
- Thus "emails stay light" is not true by construction. If the data recipient email reads the same roles, the email of a dark brand is dark.
- Email clients treat dark mode in three ways (S5):
  - No change: Apple Mail, Gmail desktop, Yahoo Mail and AOL. Apple Mail changes nothing when the email has no dark mode meta elements.
  - Partial invert: Outlook.com and the Outlook and Gmail Android apps. Only light areas change, and "areas that already have dark backgrounds" stay.
  - Full invert: the Gmail iOS app, Outlook 2021 and Office 365 for Windows, and Windows Mail. "If you already designed your emails to have a dark theme, this scheme will ironically force them to become light."

### Analysis: the semantic roles of a dark brand

Each role of [UI-0010](../../web/packages/ui/design/tokens-and-brands.md#ui-0010) needs a dark value. No new role is necessary. These roles need care:

| Role | Dark value | Why |
|---|---|---|
| page, surface, raised | Three steps of lightness, the lightest for raised | The base shadows are near black at 8 % alpha, so they do not show on a dark page. A lighter raised surface shows the card ([UI-0369](../../web/packages/ui/design/consumer-pages.md#ui-0369)). |
| modal backdrop | Black with more alpha, for example 0.6 | A backdrop of 0.45 on a dark page dims it very little. The role has no minimum ([UI-0022](../../web/packages/ui/design/tokens-and-brands.md#ui-0022)). |
| link | Lime or a light tint | The underline makes the link different from the text (WCAG SC 1.4.1), so the link colour can equal the text lightness. |
| focus ring | Lime | The outline has an offset, so it is on the page colour, not on a lime button. |
| success, warning, danger, information | Dark tinted backgrounds with light text | The light values of the other brands fail on a dark page. |
| brand (header) | Basalt black or volcanic grey | The logo must be legible on it. |

### Analysis: a candidate palette for `basalt`

The values below are sRGB hex values for the calculation. The brand file uses OKLCH. The ratios are WCAG 2.x relative luminance ratios, the same formula as the preset test (`"WCAG21"` in colorjs.io).

| Pair | Foreground | Background | Ratio | Minimum |
|---|---|---|---|---|
| default text on page | ash `#E6E8EA` | basalt black `#16181B` | 14.48 | 4.5 |
| default text on raised | ash `#E6E8EA` | volcanic grey `#2C3036` | 10.80 | 4.5 |
| muted text on raised | `#A7ADB4` | `#2C3036` | 5.86 | 4.5 |
| link on raised | electric lime `#C6F432` | `#2C3036` | 10.35 | 4.5 |
| text on primary | `#16181B` | lime `#C6F432` | 13.88 | 4.5 |
| text on primary pressed | `#16181B` | `#A2D00F` | 9.80 | 4.5 |
| strong border on raised | `#7A828C` | `#2C3036` | 3.41 | 3 |
| focus ring on raised | `#C6F432` | `#2C3036` | 10.35 | 3 |
| success text on success background | `#7EE2A8` | `#12301F` | 9.08 | 4.5 |
| danger text on danger background | `#FF9A9A` | `#3D1618` | 7.80 | 4.5 |
| link on default text (not a test pair) | `#C6F432` | `#E6E8EA` | 1.04 | none |
| lime on white (not a test pair) | `#C6F432` | `#FFFFFF` | 1.28 | none |

- The strong border is the tightest pair. A lighter grey, for example `#868E98`, gives more margin.
- Lime on white is 1.28:1, so a lime logo is not legible on white.

### Options: light and dark

| Option | What changes | Cost |
|---|---|---|
| A. A dark brand: `basalt` gives dark values for each role in its `tokens.json`. No UI has light and dark modes. | ADR 0016 (one bullet), the `color-scheme` of a dark brand, the logo rule for a dark header, the email rule. | Small. The brand directory contract and the preset test do not change. |
| B. Light and dark modes for each brand, with `prefers-color-scheme` | A `scheme` modifier in the resolver, two sets of values in each brand directory (a contract change of ADR 0023), a media query in the brand stylesheet, double contrast pairs, dark values for the lab brand and the five other presets, the Go pages of the data holder | Large. It changes each UI of the lab, and each existing brand needs dark values. |
| C. A dark brand with an optional light mode | Option A, and a second optional set in the brand directory for the light mode | Medium. An optional set breaks the rule that each token is required (BRAND-0008). |

- Analysis: Option A gives "dark first" for one brand. It ignores a consumer who prefers a light scheme. WCAG 2.2 has no success criterion that requires a light or a dark mode.
- Analysis: with Option A, a dark brand needs `color-scheme: dark`, or the native checkbox and the scroll bars stay light. Two ways give it:
  - Derived: the brand stylesheet sets `color-scheme: dark` when the OKLCH lightness of the page role is less than 0.5. The contract does not change.
  - Declared: a new field, for example `colorScheme` in `tokens.json` or `brand.json`. Each existing brand directory then needs the field (BRAND-0008, BRAND-0009).

### Analysis: the logo on a dark header

- A logo in ash or lime on a dark header fails "legible on white". Two ways meet both rules:
  - A badge logo: the wordmark and the mark on their own dark plate inside the SVG. The logo is then legible on each background. UI-0363 and DR-0116 do not change.
  - A rule change: a dark brand gives a logo that is legible on its header only. Then the `logoUri` of the brand on the Register can show an illegible logo in a different data holder that shows it on white.

### Recommendations

- Option A. Change one bullet of ADR 0016 in place: "A brand is light or dark. A dark brand gives a dark value for each semantic role, and the same contrast checks apply. No UI has light and dark modes, and no UI follows `prefers-color-scheme`." Update the consequence about the dark theme. Use the `write-adr` skill for the edit.
- Derive `color-scheme` from the lightness of the page role, in the brand stylesheet of `pkg/platform/branddir`. One requirement in the brand directory library and one in the design system. No contract change.
- Keep the contrast pairs. Add a design system rule that the raised surface of a dark brand is lighter than the page, because the base shadows do not show on a dark page.
- A badge logo for `basalt`, so that UI-0363 and DR-0116 stay.
- Run the axe-core checks of the web app on the `basalt` brand also. They find a component that uses a colour that a dark brand does not give.

## 2. The preset brand `basalt` in the brand directory

### Facts

- The files of a data recipient brand directory are `brand.json`, `tokens.json`, `logo.svg`, `mark.svg`, `logo.png`, and the optional `hero.webp`, `access.webp` and `ATTRIBUTION.md` ([DR-0113](../../services/datarecipient/design/brand.md#dr-0113)). `brand.json` has only `brandName` ([DR-0114](../../services/datarecipient/design/brand.md#dr-0114)).
- `hero.webp` is 256 KiB or less, 1200 to 2400 pixels wide, 4:3 ([DR-0118](../../services/datarecipient/design/brand.md#dr-0118)). `access.webp` is 160 KiB or less, 800 to 1600 pixels wide, 4:5 ([DR-0127](../../services/datarecipient/design/brand.md#dr-0127)).
- `logo.png` is exactly 96 pixels high, 768 pixels wide or less, with the aspect ratio of `logo.svg` ([BRAND-0016](../../pkg/platform/branddir/DESIGN.md#brand-0016), [BRAND-0017](../../pkg/platform/branddir/DESIGN.md#brand-0017)). `mark.svg` is square ([BRAND-0015](../../pkg/platform/branddir/DESIGN.md#brand-0015)).
- The two brands are different in each part of their look ([DR-0153](../../services/datarecipient/design/brand.md#dr-0153)). The primary colours are not the primary colours of a preset bank ([DR-0123](../../services/datarecipient/design/brand.md#dr-0123)). An invented domain is on `.test` ([DR-0125](../../services/datarecipient/design/brand.md#dr-0125)). A name has no "Mock" or "Example" ([DR-0124](../../services/datarecipient/design/brand.md#dr-0124)).
- [DR-0121](../../services/datarecipient/design/brand.md#dr-0121) and [DR-0122](../../services/datarecipient/design/brand.md#dr-0122) give only `sorrel`. No requirement gives `basalt` yet.
- A brand uses a font of the fixed set in `web/packages/tokens/fonts.json` ([UI-0041](../../web/packages/ui/design/tokens-and-brands.md#ui-0041), [BRAND-0012](../../pkg/platform/branddir/DESIGN.md#brand-0012)). The set has ten fonts. The presets use them in this way (each `tokens.json`):

  | Brand | Body | Headings |
  |---|---|---|
  | lab | Inter | Inter |
  | `wattle-bank` | Figtree | Bricolage Grotesque |
  | `redgum-bank` | Public Sans | Source Serif 4 |
  | `harbour-bank` | Geist | Geist |
  | `kestrel-bank` | DM Sans | Unbounded |
  | `sorrel` | DM Sans | Fraunces |

- No font of the set is free of a preset, other than JetBrains Mono for code.
- `@fontsource-variable/space-grotesk`, `@fontsource-variable/sora` and `@fontsource-variable/manrope` are at version 5.3.0 with the licence `OFL-1.1` (S9). A new font is a new npm dependency, with the controls of [ADR 0015](../adr/0015-web-toolchain-and-npm-supply-chain-controls.md).
- The Unsplash License permits copies, changes and distribution, for commercial use, with no attribution required. It excludes the sale of photos with no significant change, and a compilation that copies Unsplash. It says nothing about people, trademarks or model releases (S7). `services/datarecipient/brands/sorrel/ATTRIBUTION.md` names the photo ID and the author of each photo.

### Analysis: fonts

- DR-0153 requires a difference from `sorrel` only. A font of a bank is permitted for `basalt`, because the authorisation page of a bank shows the bank brand, not the font of the data recipient.
- Geist (body) is precise and neutral. Unbounded (headings) is wide and energetic. Neither is a font of `sorrel`. Both are in the set, so no new dependency is necessary.
- Space Grotesk is a closer match for "precise and technical", but it adds a dependency and a licence review for one brand.

### Analysis: photos

| Slot | Shape | Subjects that fit "dark rock, cities at night, high-contrast portraits, objects on dark surfaces" | Avoid |
|---|---|---|---|
| `hero.webp` | 4:3 landscape, with space for text | Basalt columns or dark volcanic rock with a lime or cool highlight; a city street at night with a low, wide view | A famous landmark, a visible brand name or logo (a sign, a shop front), a bank or a card |
| `access.webp` | 4:5 portrait, next to a form, and cropped to a band on a phone | A portrait with hard side light on a dark background; a hand with a phone on a dark surface | A face that the crop at the top of a phone cuts badly; text in the photo |

- Search terms on Unsplash: "basalt columns", "volcanic rock texture", "city night street", "low key portrait", "dark studio portrait", "phone dark desk".
- The repository owner reviews and downloads each photo, and checks that it is under the Unsplash License, not Unsplash+. The person who makes the brand crops and converts each photo with the steps of the data holder brands README.

### Recommendations

- `basalt` with the brand name "Basalt", body Geist and headings Unbounded. No new font.
- A badge logo (section 1), and `mark.svg` legible on the hero colour.
- Requirements in `brand.md` for `basalt`, as DR-0121 and DR-0122 are for `sorrel`: its name, its look and the kind of photos.

## 3. Two data recipient brands in one lab

### Facts: Compose

- `sorrel` has no profile. Its host ports are 8580 and 8585 (`compose.yaml:405-439`). Its `WEB_APP_BASE_URI` is `https://localhost:8585` and its `WEB_APP_ALLOWED_HOSTS` is `localhost:8585,127.0.0.1:8585` (`compose.yaml:424-426`).
- The three other banks have the profile `all-banks` (`compose.yaml:208` and later). `cdrlab up -all-banks` turns on the profile (`cli/cdrlab/cmd/cdrlab/lab.go:62`, `:169-180`), and `mise run up --all-banks` passes the flag (`mise.toml:363-371`).
- The planned ports put each listener in a block, with the same last digit in each service ([DR-0602](../../services/datarecipient/design/deployment.md#dr-0602), [DR-0637](../../services/datarecipient/design/deployment.md#dr-0637)). The next free block after `sorrel` (8580) is 8680.
- `lab/postgres/init.sql` creates the database and the users of each bank and of `sorrel`, also for a profile service (`init.sql:17-21`, `:35-37`). PostgreSQL runs `init.sql` only on an empty data directory ([Four preset banks in the lab](2026-11-02-four-preset-banks-in-the-lab.md)). `grants.sql:7` grants `datarecipient_app` to `sorrel`.
- `lab/certificates.json` has a public TLS entry for `sorrel` with the names `sorrel` and `localhost`.
- The session cookie name has the brand ID ([DR-0430](../../services/datarecipient/design/sign-in.md#dr-0430)). Thus two brands on `localhost` do not replace the cookie of each other.

### Facts: the Register records

- The lab seed has no data recipient record for `sorrel` yet. [DR-0630](../../services/datarecipient/design/deployment.md#dr-0630) and [DR-0631](../../services/datarecipient/design/deployment.md#dr-0631) give one legal entity "Sorrel Pty Ltd", one brand and one software product.
- The project scope gives each brand "its own name, logo, design tokens and Register participant".
- Each preset bank has its own legal entity in the seed (`services/register/seed/example.json`).
- The consent page shows the accreditation number of the legal entity of the brand ([DR-0804](../../services/datarecipient/design/consent.md#dr-0804), [DR-0715](../../services/datarecipient/design/participation.md#dr-0715)).

### Facts: the pairwise `sub`

- The data holder "MUST generate the _sub_ value as a Pairwise Pseudonymous Identifier (PPID) as described in section 8 of [OIDC]". It "MUST support the _sector_identifier_uri_ in PPID generation according to [OIDC] if this field was supplied by the client during registration" (S1, Identifiers and Subject Types).
- In OIDC, the sector identifier is the host component of a URL of the organisation of the relying party. With no `sector_identifier_uri`, it is the host component of the registered `redirect_uri` (S2).
- The `sector_identifier_uri` of the SSA is optional (S1, Client Registration).
- The data holder takes the host of the `sector_identifier_uri`, or else the one host of the `redirect_uris`, with `url.URL.Hostname()`, which removes the port (`services/dataholder/internal/app/subject.go:10-39`; [DH-0510](../../services/dataholder/design/authorisation-server.md#dh-0510), [DH-0511](../../services/dataholder/design/authorisation-server.md#dh-0511)).
- Thus `https://localhost:8585/connect/callback` and `https://localhost:8685/connect/callback` both give the sector identifier `localhost`, and a bank gives the same `sub` to a consumer in both brands.
- With a `sector_identifier_uri`, the data holder gets the document at each registration, with the connection rules of the `jwks_uri`, and refuses a redirect URI that is not in the document ([DH-2630](../../services/dataholder/design/registration.md#dh-2630) to [DH-2636](../../services/dataholder/design/registration.md#dh-2636)).
- The public listener of the data recipient serves only `/jwks`, and each other path gets 404 ([DR-0704](../../services/datarecipient/design/participation.md#dr-0704), [DR-0707](../../services/datarecipient/design/participation.md#dr-0707)).
- The data recipient does not keep the ID token or the `sub` ([DR-0913](../../services/datarecipient/design/authorisation.md#dr-0913)).

### Analysis: the pairwise `sub`

- No function of the data recipient uses the `sub`, so the lab works with the same `sub`.
- But with two legal entities, the same `sub` lets two different organisations link one consumer. This is what a pairwise identifier stops. The lab then shows a behaviour that is wrong for two real data recipients, and a team that reads the reference implementation can copy it.
- A `sector_identifier_uri` on the public listener of each brand, for example `https://basalt:8081/sector-identifier.json`, gives the sector identifiers `sorrel` and `basalt`. In a cluster, the host names are different already. The data holder needs no change.

### Facts: the umbrella chart and CI

- The umbrella chart has the Register record of the default preset data recipient brand only ([LAB-0136](../../charts/cdr-lab/DESIGN.md#lab-0136), [DR-0615](../../services/datarecipient/design/deployment.md#dr-0615)). The project constraint says that the umbrella chart deploys both.
- The values give the data holder brands as a map `brands`, with the preset names as keys ([LAB-0010](../../charts/cdr-lab/DESIGN.md#lab-0010)). The values already have `participants.dataRecipients`, a list of more Register records in the load file format (`charts/cdr-lab/values.yaml:111-115`).
- The release of the cluster job runs the default preset brand only, with no route ([LAB-0114](../../charts/cdr-lab/DESIGN.md#lab-0114)). `lint:chart` renders each optional part ([LAB-0118](../../charts/cdr-lab/DESIGN.md#lab-0118)).
- The CI job of the data recipient image starts only `sorrel` and its dependencies, and runs the browser tests of the project `datarecipient-app` (`.github/workflows/ci.yml:855-867`). A CI step checks the compose file with the profile `all-banks` (`ci.yml:335-336`).

### Recommendations

- Compose: a service `basalt` with the profile `all-recipients`, and a flag `--all-recipients` for `cdrlab up` and `mise run up`, as the banks have. Host ports 8680 (internal), 8681 (public) and 8685 (web app). The database and the users in `init.sql` with no condition, and the grant in `grants.sql`. A public TLS entry with `basalt` and `localhost`, and a client certificate entry. `MAIL_FROM` `no-reply@basalt.test`.
- The Register seed has the `basalt` records also when the profile is off, as it has the four banks.
- Two legal entities, "Sorrel Pty Ltd" and "Basalt Pty Ltd", with different accreditation numbers. This follows the project scope and the banks, and each consent page then shows a different number.
- A `sector_identifier_uri` for each brand, on its public listener. The public listener then serves `/jwks` and `/sector-identifier.json`. This changes DR-0704 and DR-0707.
- The umbrella chart: a map of data recipient brands with the preset names as keys, as `brands` is. The name of the key is a new convention (section 7). The cluster job keeps the default brand only. `lint:chart` renders both.
- CI: the data recipient job starts `basalt` too, and runs a short browser test on it: the brand name, the logo, the colours, and the axe-core checks of each page. The full journeys stay on `sorrel`.

## 4. More banks after the onboarding

### Facts

- The home page has an action to connect a bank, with no condition ([DR-0800](../../services/datarecipient/design/consent.md#dr-0800)). With no connection, the home page says so and has the action ([DR-1100](../../services/datarecipient/design/accounts-and-transactions.md#dr-1100)). With connections, it lists each one, newest first ([DR-1101](../../services/datarecipient/design/accounts-and-transactions.md#dr-1101)).
- "A member can have more than one connection, also to the same bank. Each connection has its own consent and its own arrangement." ([DR-0918](../../services/datarecipient/design/authorisation.md#dr-0918)). Each confirmation at the bank makes a new arrangement ([DH-0832](../../services/dataholder/design/authorisation.md#dh-0832)).
- The data recipient registers with a bank before the first flow at that bank, and keeps one registration for each bank ([DR-0725](../../services/datarecipient/design/participation.md#dr-0725) to [DR-0727](../../services/datarecipient/design/participation.md#dr-0727)).
- The specification has no onboarding step sequence. After the member details, the member goes to the home page.
- The CDR Rules have no rule that limits a consumer to one consent for each data holder. Rule 4.12 limits the period (12 months), the data minimisation and the categories of consent (S6, rule 4.12(1) to (3)). Rule 1.8 forbids a collection of "more CDR data than is reasonably needed" (S6).
- The CDS uses `cdr_arrangement_id` in the request object only to amend an arrangement (S1, Specifying an existing arrangement). The data holder does not support amendment ([data holder non-goals](../../services/dataholder/design/README.md#non-goals)).
- The bank selection page offers each brand that is `ACTIVE` with the industry `banking` ([DR-0719](../../services/datarecipient/design/participation.md#dr-0719)). The lab seed has the four preset banks, also when the profile `all-banks` is off (`compose.yaml:479`). The other banking brands of the seed are "Mock Mutual", which has only an interim ID, and "Former Bank", which is `REMOVED` (`services/register/seed/example.json`).
- Thus the default lab offers four banks, but only `wattle-bank` runs. A registration with a bank that does not run fails, and the web app says that the bank cannot be connected now ([DR-0729](../../services/datarecipient/design/participation.md#dr-0729)).

### Analysis

- Milestone 2 already gives the path from the home page and more than one connection. Milestone 3 has little new behaviour for "more banks". It needs a test that connects two different banks, as the project acceptance criterion says.
- A second consent at the same bank for the same data collects the same data two times. In our interpretation, rule 1.8 does not forbid it, because the consumer asks for it, but the brand gains nothing. A label "Connected" on the selection page tells the member before they start.
- A browser test of two banks needs two banks in the lab. In CI, the data recipient job then starts `wattle-bank` and one more bank, for example `redgum-bank`, with the profile `all-banks`.

### Recommendations

- On the bank selection page, show "Connected" for each bank that has a connection of the member. Do not remove the bank from the list (DR-0918).
- A browser test: a member connects `wattle-bank`, then `redgum-bank` from the home page, and sees the accounts of both. The test makes its own customers at both banks.
- Keep the four banks in the default lab and the message of DR-0729. Option for later: the data recipient reads Get Status of each bank and shows a bank that does not answer as not available.

## 5. The conformance suite tests the data recipient as a participant

### Facts

- The suite tests only CDR behaviour, through the network interfaces of the deployment. A test can use a different interface to set up a state, but does not check that interface ([ADR 0019](../adr/0019-limit-the-conformance-suite-to-cdr-conformance.md); [CONF-0001](../../conformance/DESIGN.md#conf-0001) to [CONF-0005](../../conformance/DESIGN.md#conf-0005)).
- A test gets each setting from an environment variable that `compose.yaml` or the cluster Job gives, and fails when it is not set ([CONF-0012](../../conformance/DESIGN.md#conf-0012), [CONF-0013](../../conformance/DESIGN.md#conf-0013)). The cluster Job copies the environment of the compose service ([CONF-0058](../../conformance/DESIGN.md#conf-0058), `mise.toml:605-625`).
- The data recipient README lists "The tests of the data recipient as a participant in the conformance suite" as a non-goal of milestones 1 and 2 ([data recipient non-goals](../../services/datarecipient/design/README.md#non-goals)).
- CDS behaviours of a data recipient that a test can see from outside (S1):
  - The JWKS endpoint: TLS, no client authentication, no bearer token. The key set "MUST NOT contain multiple keys with the same _kid_" (JSON Web Key Set endpoint).
  - The public keys of a software product "MUST only be obtained from the URI registered with the CDR Register" (OIDC Client Types).
  - The CDR Arrangement Revocation endpoint is at `<RecipientBaseUri>/arrangements/revoke`, TLS, with a bearer token. A data recipient "MUST support the 'CDR Arrangement JWT' method", "MUST NOT reject requests including the _cdr_arrangement_id_ as a form parameter", and must validate that the two are identical. It gives 204 on success and 422 "Invalid Consent Arrangement" for an unknown arrangement. An arrangement that is not related to the caller "MUST be rejected" (CDR Arrangement Revocation endpoint).
  - A data recipient authenticates a data holder with the self-signed JWT method (Client Authentication). It verifies the JWT with the JWKS of the data holder brand on the Register.
- The data holder records the outcome of each notice, and the suite reads it from the operator interface as an exception ([CONF-0029](../../conformance/DESIGN.md#conf-0029)).
- The suite already serves `/jwks`, `/sector-identifier.json` and `/arrangements/revoke` as a data recipient (`conformance/internal/labtest/recipient.go:71`), and has client code for DCR, PAR and JARM in its test packages.
- The revocation endpoint of the data recipient comes in P-CDR-14 ([DR-0751](../../services/datarecipient/design/participation.md#dr-0751)).

### Analysis: what a black-box test can check

| Behaviour | How the test sees it | Milestone |
|---|---|---|
| The JWKS: TLS with a certificate from the public CA, no client certificate request, unique `kid` values, keys that can sign with PS256 | A TLS request to the JWKS URI | 3 |
| The JWKS URI and the recipient base URI of the Register record are the URIs that the data recipient serves | The record from the Register (operator interface for set-up), then a request to each URI | 3 |
| The registration with each preset bank, a PAR with PKCE and JARM, and a token exchange | The suite drives a consumer through the web app API and the bank pages (set-up), and checks the arrangement at the bank (CONF-0029 exception) | 3 |
| The request objects, client assertions and headers of the data recipient | Only a data holder sees them. The suite must act as a data holder, with a test brand on the Register. | Later |
| The notice of the end of an arrangement: 204 for a known arrangement, 422 for an unknown one, refusal of a bad JWT | A withdrawal at the bank gives the notice; the outcome is in the operator interface of the bank. For 422 and a bad JWT, the suite acts as a test data holder brand whose JWKS it serves. | P-CDR-14 |

- A test data holder brand that is `ACTIVE` with `banking` shows in the bank list of each data recipient brand (DR-0719). A test that adds it through the Register operator interface keeps it out of a new lab.
- The suite gets the endpoints in two ways: environment variables, for example `DATARECIPIENT_PUBLIC_URL` and `DATARECIPIENT_SOFTWARE_PRODUCT_ID`, or the Register record. The environment variable follows CONF-0012. The Register record also proves that the record agrees with the service.

### Recommendations

- Milestone 3: a test package `conformance/datarecipient` with the JWKS tests and one sequence test of a connection to the default bank. A test of each preset bank with each brand needs `--all-banks` and `--all-recipients`, so the conformance run in CI keeps the default bank and the default brand, and the requirements give the other pairs as a lab verification.
- The endpoints from environment variables, and a check that the Register record has the same URIs.
- Leave a test data holder in the suite for later. Write it in the specification as a gap.
- Remove the non-goal "The tests of the data recipient as a participant" from the README of the data recipient specification.

## 6. Email of a dark brand

### Options

| Option | What the email reads | Result |
|---|---|---|
| A. The roles of the brand, as the data holder email does | brand, page, surface, border, fg, heading, fg-muted | A dark email for `basalt`. Full-invert clients make it light, with colours that the contrast test did not check (S5). |
| B. The header from the brand, the body from the lab brand | brand and `logo.png` for the header; the lab brand roles for the body and the link | A light email for each brand. The header stays dark in no-change and partial-invert clients. Each pair is a pair that a contrast test checks. |
| C. Light email values in each brand directory | New tokens | A contract change for one email. |

### Recommendation

- Option B for the data recipient emails of each brand. Write it in `email.md`. The email has no `color-scheme` meta element, so Apple Mail does not change it (S5).

## 7. Risks and decisions for the requirements PR

| Item | Options | Recommendation |
|---|---|---|
| The form of the dark theme (ADR 0016) | A. A dark brand, no modes. B. Light and dark modes for each brand with `prefers-color-scheme`. C. A dark brand with an optional light mode. | A, with one bullet of ADR 0016 changed in place. "Dark first" then means "dark only" for `basalt`. A decision of the repository owner. |
| `color-scheme` of a dark brand | Derived from the lightness of the page role. A new field in the brand directory. | Derived. No contract change. |
| Shadows on a dark page | A brand elevation token. A lighter raised surface. | A lighter raised surface, as a design system rule. Shadows stay in the base set. |
| The logo on a dark header and on white | A badge logo. A rule change for a dark brand. | A badge logo. UI-0363 and DR-0116 stay. |
| The email of a dark brand | A. Brand roles (dark). B. Brand header, lab body. C. New email tokens. | B for each data recipient brand. |
| The fonts of `basalt` | Fonts of the set (Geist, Unbounded). A new font (Space Grotesk). | Geist and Unbounded. No new dependency. |
| The photos | The owner selects from Unsplash | A night street or basalt rock for `hero.webp`, a low-key portrait for `access.webp`. No visible brand, landmark or text. |
| The compose profile and flag | `all-recipients` and `--all-recipients`. Add `basalt` to `all-banks`. Both brands by default. | `all-recipients`, as the project constraint and the banks have. New names: a proposal for the owner. |
| Register records | One legal entity with two brands. Two legal entities. | Two legal entities, as the project scope and the banks have. |
| The same pairwise `sub` for two brands on `localhost` | Accept it. A `sector_identifier_uri` for each brand. A host name for each brand. | A `sector_identifier_uri` on each public listener. No data holder change. DR-0704 and DR-0707 change. |
| The key of the data recipient brands in the umbrella values | `dataRecipients` (near `participants.dataRecipients`). A different name, for example `recipientBrands`. | A name that is not `dataRecipients`, so that it is not confused with the load records. A new convention: a proposal for the owner. |
| CI | `sorrel` only. Both brands. | Both brands in the data recipient job, with a short brand test and axe-core on `basalt`. The cluster job keeps the default brand. |
| More banks | No change. A "Connected" label. Hide a connected bank. | A "Connected" label, and a browser test with two banks. |
| Banks that do not run in the default lab | Accept DR-0729. Get Status of each bank. | Accept DR-0729 now. Get Status is an option for later. |
| The conformance scope for the data recipient | JWKS and a connection now. A test data holder in the suite. | JWKS and one connection sequence now. A test data holder later, as a gap. |
| How the suite gets the endpoints | Environment variables. The Register record. | Environment variables, and a check against the Register record. |

## Main findings

- The preset contrast test already reads each directory in `services/datarecipient/brands/`, and its pairs do not depend on light or dark. A dark `basalt` gets the checks with no change to the test.
- A dark brand needs no new semantic role. It needs a lighter raised surface (the base shadows do not show on a dark page), dark status colours and `color-scheme: dark`, which the repository does not set anywhere.
- A dark brand with no light mode is the smallest change to ADR 0016. Light and dark modes for each brand change the brand directory contract and each existing brand.
- Electric lime on white is 1.28:1, so a lime or ash logo fails the rule that a logo is legible on white. A badge logo meets the rule.
- The data holder email reads the page, surface and text roles of the brand. An email that copies it is dark for `basalt`, and full-invert email clients make a dark email light.
- Each font of the fixed set is in use by a preset. Geist and Unbounded fit `basalt` with no new dependency.
- The data holder removes the port from the redirect URI host, so two data recipient brands on `localhost` get the same pairwise `sub`. A `sector_identifier_uri` for each brand separates them with no data holder change.
- Milestone 2 already permits more connections, also to the same bank. No CDR rule limits a consumer to one consent for each data holder.
- The default lab offers four banks to a data recipient, but only one runs.
- A black-box test can check the JWKS of a data recipient and a full connection now. The request objects and the headers of the data recipient are visible only to a data holder.
