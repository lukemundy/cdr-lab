# Mock data recipient: Brand

This area covers an instance's brand identity, how the brand is selected, the files of a brand directory and their validation, and the two preset brands `sorrel` and `basalt`.

## Identity of the brand

- <a id="dr-0100"></a>**DR-0100** One instance of the data recipient is one data recipient brand. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: a brand directory as the data holder has](#dr-0150))
- <a id="dr-0101"></a>**DR-0101** The instance gets its brand identity from its configuration. For example, the configuration selects the brand directory and supplies the brand ID. ([Judgement: a brand directory as the data holder has](#dr-0150))
- <a id="dr-0102"></a>**DR-0102** The brand ID is the brand's `dataRecipientBrandId` on the Register, and the configuration supplies it. ([CDS: Register API schemas][cds-register-schemas])
- <a id="dr-0103"></a>**DR-0103** The brand ID is a value that a cookie name can contain, for example a UUID. The instance does not start with an invalid brand ID. ([RFC 6265, section 4.1.1][rfc6265-syntax]; [the session cookie name](sign-in.md#dr-0430))
- <a id="dr-0104"></a>**DR-0104** The brand name is the brand's `brandName` on the Register. ([CDS: Register API schemas][cds-register-schemas])
- <a id="dr-0105"></a>**DR-0105** The brand directory supplies the brand name, and the data recipient has no other setting for it. ([Judgement: a brand directory as the data holder has](#dr-0150))
- <a id="dr-0106"></a>**DR-0106** The web app and every email show the brand name and logo. ([the header of every page](web-app.md#dr-0220); [the header of every email](email.md#dr-0504))

## Selection of the brand

- <a id="dr-0107"></a>**DR-0107** The configuration selects the brand with exactly one of these two settings. ([Judgement: brand settings whose names start with `DATA_RECIPIENT_BRAND`](#dr-0151))
  - `DATA_RECIPIENT_BRAND`: the name of a preset brand
  - `DATA_RECIPIENT_BRAND_DIR`: the path to a brand directory
- <a id="dr-0108"></a>**DR-0108** Neither brand setting has a default. ([Judgement: a brand directory as the data holder has](#dr-0150))
- <a id="dr-0109"></a>**DR-0109** The subcommand `serve` needs one brand setting, and the subcommand `migrate` needs none. ([a process needs only the settings that it uses](non-functional-requirements.md#dr-0010))
- <a id="dr-0110"></a>**DR-0110** When both brand settings are present, or neither, a subcommand that needs a brand setting does not start. ([Judgement: a brand directory as the data holder has](#dr-0150))
- <a id="dr-0111"></a>**DR-0111** The preset brands are brand directories built into the data recipient. Any instance can run any preset brand without a file from outside the data recipient. ([Judgement: a brand directory as the data holder has](#dr-0150))
- <a id="dr-0112"></a>**DR-0112** A lab user adds a brand by supplying a brand directory and configuration, without changing the code. ([Judgement: a brand directory as the data holder has](#dr-0150))

## Files of a brand directory

- <a id="dr-0113"></a>**DR-0113** A brand directory has these files and no others. Only the photos and `ATTRIBUTION.md` are optional. ([Judgement: a brand directory as the data holder has](#dr-0150))
  - `brand.json`: the brand file
  - `tokens.json`: the brand's design tokens
  - `logo.svg`: the logo, for the web app header
  - `mark.svg`: the brand's square symbol, for the web app icon
  - `logo.png`: the logo, for the header of every email
  - `hero.webp`: the landing page photo
  - `access.webp`: the photo for the sign-up, sign-in and password reset pages
  - `ATTRIBUTION.md`: each photo's source, author and licence
- <a id="dr-0114"></a>**DR-0114** The brand file `brand.json` has one field, `brandName`, and it is required. ([CDS: Register API schemas][cds-register-schemas])
- <a id="dr-0115"></a>**DR-0115** The data recipient does not read or serve `ATTRIBUTION.md`. ([Judgement: a brand directory as the data holder has](#dr-0150))
- <a id="dr-0116"></a>**DR-0116** The logo is legible on the brand's header colour and on white. ([WCAG 2.2, SC 1.4.11][wcag-1-4-11])

## Validation of the brand directory

- <a id="dr-0117"></a>**DR-0117** A brand directory follows every rule of the brand directory library and the design system's contrast rules. The list below groups these rules. ([Judgement: a brand directory as the data holder has](#dr-0150))
  - [the files of every brand directory](../../../pkg/platform/branddir/DESIGN.md#brand-0001) and [the rules for `brandName`](../../../pkg/platform/branddir/DESIGN.md#brand-0006)
  - [the validation of a brand directory](../../../pkg/platform/branddir/DESIGN.md#brand-0009)
  - [a brand's text contrast](../../../web/packages/ui/design/tokens-and-brands.md#ui-0013) and [a brand's focus ring contrast](../../../web/packages/ui/design/tokens-and-brands.md#ui-0014)
  - for a dark brand, [a dark brand's surfaces](../../../web/packages/ui/design/tokens-and-brands.md#ui-0051) and [a dark brand's status colours](../../../web/packages/ui/design/tokens-and-brands.md#ui-0053)
- <a id="dr-0118"></a>**DR-0118** `hero.webp` is 256 KiB or less and 1200 to 2400 pixels wide. Its aspect ratio is 4:3, with 2 % tolerance. ([Judgement: a hero photo of 4:3 for a phone screen](#dr-0152))
- <a id="dr-0127"></a>**DR-0127** `access.webp` is 160 KiB or less and 800 to 1600 pixels wide. Its aspect ratio is 4:5, with 2 % tolerance. ([Judgement: a portrait photo of 4:5 next to a form](#dr-0154))
- <a id="dr-0119"></a>**DR-0119** At start-up, the data recipient does not check a brand's contrast. A test in the web workspace checks each preset brand. ([Judgement: a brand directory as the data holder has](#dr-0150))
- <a id="dr-0120"></a>**DR-0120** Each process that needs a brand setting validates the brand directory at start-up. When a rule fails, the process does not start, and its error names the file and the rule. ([Judgement: a brand directory as the data holder has](#dr-0150))

## Preset brands

- <a id="dr-0121"></a>**DR-0121** The data recipient contains the preset brand `sorrel`, with the brand name "Sorrel". It is the default preset brand. ([Judgement: a brand directory as the data holder has](#dr-0150))
- <a id="dr-0122"></a>**DR-0122** `sorrel` looks light, playful and warm. Its primary colours are a leaf green and a rose on a cream background, and its photos show gardens, markets and people outdoors. ([Judgement: two brands that are different in each part of their look](#dr-0153))
- <a id="dr-0123"></a>**DR-0123** No preset brand shares a primary colour with a preset data holder brand. For example, `sorrel` has no yellow, red or blue primary colour. ([Judgement: two brands that are different in each part of their look](#dr-0153))
- <a id="dr-0124"></a>**DR-0124** The brand names, email addresses and host names of every preset brand and of the lab configuration do not contain "Mock", "Example" or a similar word. ([the data holder's realistic names](../../dataholder/design/brand.md#dh-0361))
- <a id="dr-0125"></a>**DR-0125** An invented domain uses the top-level domain `.test`, for example `sorrel.test`. ([RFC 6761, section 6.2][rfc6761-test])
- <a id="dr-0128"></a>**DR-0128** The data recipient contains the preset brand `basalt`, with the brand name "Basalt" and both photos, `hero.webp` and `access.webp`. ([Judgement: two brands that are different in each part of their look](#dr-0153))
- <a id="dr-0129"></a>**DR-0129** `basalt` is [a dark brand](../../../web/packages/ui/design/tokens-and-brands.md#ui-0037) with no light mode. ([Judgement: a dark brand with no light mode](#dr-0155))
- <a id="dr-0130"></a>**DR-0130** `basalt` looks confident, modern, precise and energetic. Its primary colours are near basalt black `#16181B` and volcanic grey `#2C3036`. Its secondary colours are near electric lime `#C6F432` and ash `#E6E8EA`. ([Judgement: two brands that are different in each part of their look](#dr-0153))
- <a id="dr-0131"></a>**DR-0131** The body font and heading font of `basalt` come from [the design system's fixed set](../../../web/packages/ui/design/tokens-and-brands.md#ui-0041), and neither is a `sorrel` font. ([Judgement: two brands that are different in each part of their look](#dr-0153))
- <a id="dr-0132"></a>**DR-0132** The photos of `basalt` show dark rock, cities at night, high-contrast portraits or objects on dark surfaces. They show no famous landmark, and no brand name, logo or text of a real organisation. ([Judgement: two brands that are different in each part of their look](#dr-0153))
- <a id="dr-0133"></a>**DR-0133** The `basalt` logo is a badge: its mark and wordmark sit on a dark plate inside the image, so the logo is legible on white and on the header colour. ([the logo on the header colour and on white](#dr-0116); [Judgement: a badge logo for a dark brand](#dr-0156))
- <a id="dr-0126"></a>**DR-0126** Each preset brand photo has a licence that permits copying and distribution. `ATTRIBUTION.md` names each photo, its author and its licence. ([Unsplash License][unsplash-license])

## Judgements

### <a id="dr-0150"></a>DR-0150 A brand directory as the data holder has

- Kind: choice
- Basis: Step 3.3. The CDS defines a data recipient brand's name and logo on the Register ([CDS: Register API schemas][cds-register-schemas]), and says nothing about how the software obtains them. The data holder gets its brand from a strict brand directory ([ADR 0023][adr-0023]).
- Reason: One brand directory format for both kinds of instance is the least complex for a lab user. The data recipient has no product catalogue, BSB, layout or category photos, so its directory has fewer files.

### <a id="dr-0151"></a>DR-0151 Brand settings whose names start with `DATA_RECIPIENT_BRAND`

- Kind: choice
- Basis: Step 3.3. The data holder uses `DATA_HOLDER_BRAND` and `DATA_HOLDER_BRAND_DIR` ([the data holder's brand settings](../../dataholder/design/brand.md#dh-0314)).
- Reason: The same names, with the component name, let a lab user configure both kinds of instance the same way.

### <a id="dr-0152"></a>DR-0152 A hero photo of 4:3 for a phone screen

- Kind: choice
- Basis: Step 3.3. The web app is mobile-first ([the web app is mobile-first](web-app.md#dr-0216)). The data holder sets its photo sizes for a pixel ratio of 2 ([the data holder's photo sizes](../../dataholder/design/brand.md#dh-0378)).
- Reason: A 4:3 photo fills the width of a phone screen and leaves room for the landing page's text and actions. One aspect ratio is the least complex.

### <a id="dr-0153"></a>DR-0153 Two brands that are different in each part of their look

- Kind: choice
- Basis: Step 3.3. A data holder's authorisation page shows the data holder's brand and the data recipient's brand name together ([the data recipient on the authorisation page](../../dataholder/design/authorisation.md#dh-0802)).
- Reason: Brands that differ in every part reveal any part of the web app that ignores the brand. Colours unlike a bank's help the consumer tell the brands apart.

### <a id="dr-0154"></a>DR-0154 A portrait photo of 4:5 next to a form

- Kind: choice
- Basis: Step 3.3. The membership pages have a form, and the web app has a layout 1280 CSS pixels wide ([the web app is mobile-first](web-app.md#dr-0216)). The data holder sets its photo sizes for a pixel ratio of 2 ([the data holder's photo sizes](../../dataholder/design/brand.md#dh-0378)).
- Reason: A portrait photo fills the side of a wide page next to a narrow form, and a crop of it forms a band above the form on a phone. A width of 800 to 1600 pixels is sharp at a pixel ratio of 2 in a panel up to 800 CSS pixels wide. The size limit keeps a brand with two photos far below the directory limit.

### <a id="dr-0155"></a>DR-0155 A dark brand with no light mode

- Kind: choice
- Basis: Step 3.3. A brand can be dark, and offering both a light mode and a dark mode for one brand is a non-goal ([ADR 0016][adr-0016]). The primary colours of `basalt` are [basalt black and volcanic grey](#dr-0130).
- Reason: A dark brand shows that the web app and the design system work on a dark page, which a light brand test does not show. One set of values leaves the brand directory contract and the contrast checks unchanged.

### <a id="dr-0156"></a>DR-0156 A badge logo for a dark brand

- Kind: choice
- Basis: Step 3.2. The Register supplies the brand's logo to each data holder, which can show it on white ([the logo on the brand colour and on white](../../../web/packages/ui/design/consumer-pages.md#ui-0363)). Electric lime on white has a contrast ratio of 1.28:1 ([WCAG 2.2, SC 1.4.11][wcag-1-4-11]).
- Reason: A light logo for a dark header is not legible on white. A dark plate inside the image makes one file legible on any background, so the logo rule does not change.

[adr-0016]: ../../../docs/adr/0016-design-system-on-shadcn-base-ui-and-dtcg-tokens.md
[adr-0023]: ../../../docs/adr/0023-give-the-brand-of-a-data-holder-as-a-strict-brand-directory.md
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[rfc6265-syntax]: https://www.rfc-editor.org/rfc/rfc6265#section-4.1.1
[rfc6761-test]: https://www.rfc-editor.org/rfc/rfc6761#section-6.2
[unsplash-license]: https://unsplash.com/license
[wcag-1-4-11]: https://www.w3.org/TR/WCAG22/#non-text-contrast
