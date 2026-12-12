# Mock data holder: Brand

This area covers a data holder instance's brand: the brand directory, the preset brands, and the name, logo, colours and fonts that the data holder shows.

## Identity of the brand

- <a id="dh-0300"></a>**DH-0300** One instance of the data holder is one data holder brand. ([CDR Support: White Labelled brands in the CDR][support-white-label]; [CDS: Multi-Brand Support][cds-multi-brand])
- <a id="dh-0301"></a>**DH-0301** Each brand has its own product reference data, Get Status and Get Outages endpoints. ([CDR Support: White Labelled brands in the CDR][support-white-label])
- <a id="dh-0302"></a>**DH-0302** The instance takes its brand identity from its configuration. For example, the configuration selects the brand directory and sets the brand ID. ([Judgement: the brand of an instance from its configuration](#dh-0370))
- <a id="dh-0303"></a>**DH-0303** The instance takes its base URIs from its configuration. ([Judgement: the brand of an instance from its configuration](#dh-0370))
- <a id="dh-0304"></a>**DH-0304** The brand name is the brand's `brandName` on the Register. ([CDS: Register API schemas][cds-register-schemas])
- <a id="dh-0305"></a>**DH-0305** The brand directory supplies the brand name, and the data holder has no other setting for it. ([Judgement: the brand directory is the one source of the brand name](#dh-0371))
- <a id="dh-0306"></a>**DH-0306** The consumer pages, the operator console and the OTP email show the brand name. ([the brand on the consumer pages](authorisation.md#dh-0836); [the brand in the console](operator-console.md#dh-1466); [the brand name as the sender name of an email](../../../pkg/platform/email/DESIGN.md#mail-0001))
- <a id="dh-0307"></a>**DH-0307** The brand ID is the brand's `dataHolderBrandId` on the Register, and the configuration supplies it. ([CDS: Register API schemas][cds-register-schemas])
- <a id="dh-0308"></a>**DH-0308** When the data holder calls a software product, the brand's client ID is its brand ID. ([CDS: Data Holders calling Data Recipients][cds-dh-calling-dr])
- <a id="dh-0309"></a>**DH-0309** The brand has a record on the Register, and its `publicBaseUri` and `productBaseUri` are the instance's base URIs. ([CDS: Participant Endpoints][cds-participant-endpoints]; [CDS: Register API schemas][cds-register-schemas])
- <a id="dh-0310"></a>**DH-0310** When the brand on the Register has no `productBaseUri`, the brand has no product reference data endpoints. ([CDS: Participant Endpoints][cds-participant-endpoints])
- <a id="dh-0311"></a>**DH-0311** The brand's `infosecBaseUri` on the Register is the instance's issuer, and a software product uses it to find the OpenID Provider configuration. ([CDS: Participant Endpoints][cds-participant-endpoints])
- <a id="dh-0312"></a>**DH-0312** The brand has its own issuer, and a second brand is a second instance with a different issuer. ([CDS: Multi-Brand Support][cds-multi-brand])
- <a id="dh-0313"></a>**DH-0313** The brand's `logoUri` on the Register is the URL of the logo that the instance serves on its public base URI. For example, `<public base URI>/brand/logo.svg`. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: the logo on the public base URI](#dh-0372))

## Selection of the brand

- <a id="dh-0314"></a>**DH-0314** The configuration selects the brand with exactly one of these two settings. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023]; [Judgement: brand settings whose names start with `DATA_HOLDER_BRAND`](#dh-0373))
  - `DATA_HOLDER_BRAND`: the name of a preset brand
  - `DATA_HOLDER_BRAND_DIR`: the path of a brand directory
- <a id="dh-0315"></a>**DH-0315** Neither brand setting has a default. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="dh-0316"></a>**DH-0316** The subcommands `api`, `serve` and `seed` need one brand setting. The subcommand `worker` needs no brand setting. ([a process needs only the settings that it uses](non-functional-requirements.md#dh-0010); [Judgement: brand settings whose names start with `DATA_HOLDER_BRAND`](#dh-0373))
- <a id="dh-0317"></a>**DH-0317** When both brand settings are present, or neither, a subcommand that needs one fails to start. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="dh-0318"></a>**DH-0318** The preset brands are brand directories built into the data holder, so any instance can run any preset brand without a file from outside the data holder. ([Judgement: the final image contains only the binary (ADR 0018)][adr-0018]; [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="dh-0319"></a>**DH-0319** A lab user adds a brand by adding a brand directory and configuration, without changing any code. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="dh-0320"></a>**DH-0320** A brand directory holds only the parts of the brand that are the same in every deployment. The deployment's configuration supplies these parts. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
  - the brand ID
  - the base URIs
  - the keys and the certificates
  - the sender address of the email

## Files of a brand directory

- <a id="dh-0321"></a>**DH-0321** A brand directory contains [the files common to every brand directory](../../../pkg/platform/branddir/DESIGN.md#brand-0001) and the files in the table that follows, and no others. Only the photos are optional. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023]; [a service adds its own files](../../../pkg/platform/branddir/DESIGN.md#brand-0025))

| ID | File | Required | Content | Source |
|---|---|---|---|---|
| <a id="dh-0322"></a>**DH-0322** | `brand.json` | Yes | The [brand file](#dh-0331) fields | [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023] |
| <a id="dh-0327"></a>**DH-0327** | `products.json` | Yes | The brand's product catalogue, in the format of [a load file](product-reference-data.md#dh-0234) | [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023] |
| <a id="dh-0328"></a>**DH-0328** | `hero.webp` | No | The hero photo for the online bank site's landing page, with the layout's aspect ratio | [the hero photo on the landing page](online-bank-site.md#dh-1841); [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023] |
| <a id="dh-0329"></a>**DH-0329** | `category-<anchor>.webp` | No | The photo of a CDS product category on the online bank site, named with the category's anchor. For example, `category-term-deposits.webp`. | [CDS: Product Categories][cds-product-categories]; [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023] |

- <a id="dh-0331"></a>**DH-0331** The brand file `brand.json` has these fields, all required. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023]; [Judgement: the field name `brandName`, as on the Register](#dh-0374))
  - `brandName`: the brand name, which follows [the brand name rules](../../../pkg/platform/branddir/DESIGN.md#brand-0006)
  - `bsb`: the BSB for accounts that a consumer opens on the online bank site
  - `layout`: the online bank site's layout
- <a id="dh-0334"></a>**DH-0334** The `bsb` has 6 digits and follows the operator interface's `bsb` rule. ([the BSB rule](operator-interface.md#dh-0739); [Judgement: the BSB of the brand for an account that the consumer opens](online-bank-site-accounts.md#dh-2304))
- <a id="dh-0335"></a>**DH-0335** The `layout` is one of these values. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023]; [the online bank site's layouts](online-bank-site.md#dh-1834))
  - `meadow`
  - `ledger`
  - `horizon`
  - `updraft`
- <a id="dh-0337"></a>**DH-0337** An empty catalogue is valid. For example, `products.json` can be `{"products": []}`. ([Judgement: a catalogue with no products is valid](#dh-0375))

## Validation of the brand directory

- <a id="dh-0343"></a>**DH-0343** Each pair of text and background roles in a brand has a contrast of at least 4.5:1. Each focus ring and control boundary has a contrast of at least 3:1 against its background. ([WCAG 2.2, SC 1.4.3][wcag-1-4-3]; [WCAG 2.2, SC 1.4.11][wcag-1-4-11]; [a brand's text contrast](../../../web/packages/ui/design/tokens-and-brands.md#ui-0013); [a brand's focus ring contrast](../../../web/packages/ui/design/tokens-and-brands.md#ui-0014))
- <a id="dh-0344"></a>**DH-0344** At start-up, the data holder does not check a brand's contrast. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="dh-0352"></a>**DH-0352** `hero.webp` is 256 KiB or less and 1200 to 2400 pixels wide. Its aspect ratio matches the layout's, within a tolerance of 2 %. ([Judgement: photo sizes that are sharp at a pixel ratio of 2](#dh-0378))
- <a id="dh-0353"></a>**DH-0353** Each category photo is 96 KiB or less and 800 to 1200 pixels wide. Its aspect ratio is 4:3, within a tolerance of 2 %. ([Judgement: photo sizes that are sharp at a pixel ratio of 2](#dh-0378))
- <a id="dh-0355"></a>**DH-0355** A category photo's name is the anchor of one of the CDS product categories, and the data holder refuses any other name. ([CDS: Product Categories][cds-product-categories]; [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="dh-0356"></a>**DH-0356** A photo for a category with no current product is valid. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="dh-0358"></a>**DH-0358** The API process and the product load each validate the brand directory at start-up, checking every rule in this area and [every rule in the brand directory library](../../../pkg/platform/branddir/DESIGN.md#brand-0009). ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])

## Preset brands

- <a id="dh-0346"></a>**DH-0346** The data holder includes these four preset brands, and `wattle-bank` is the default. ([Judgement: the name of the preset brand for each name of its instance](#dh-0379))
  - `wattle-bank`, with the brand name "Wattle Bank"
  - `redgum-bank`
  - `harbour-bank`
  - `kestrel-bank`
- <a id="dh-0360"></a>**DH-0360** In the lab, an instance's compose service, host name, database and certificate directory are all named after its preset brand. For example, the `wattle-bank` instance has the host name `wattle-bank`. ([Judgement: the name of the preset brand for each name of its instance](#dh-0379))
- <a id="dh-0361"></a>**DH-0361** The brand names, product names, email addresses and host names of each preset brand and of the lab configuration do not contain "Mock", "Example" or a similar word. ([Judgement: realistic names in the lab](#dh-0380))
- <a id="dh-0362"></a>**DH-0362** An invented domain uses the `.test` top-level domain. For example, `wattlebank.test`. ([RFC 6761, section 6.2][rfc6761-test]; [Judgement: `.test` for an invented domain](#dh-0381))
- <a id="dh-0363"></a>**DH-0363** By default, the lab runs only the default preset brand. ([Judgement: one preset brand by default](deployment.md#dh-1360))
- <a id="dh-0364"></a>**DH-0364** On the lab's Register, the default preset brand has its own legal entity with one brand. ([Judgement: realistic names in the lab](#dh-0380))
- <a id="dh-0365"></a>**DH-0365** The lab can also run all four preset brands at once. Each is its own instance of the same data holder image with its own issuer, and the instances differ only in their configuration. ([CDS: Multi-Brand Support][cds-multi-brand]; [the compose profile of the other preset brands](deployment.md#dh-1303))

## Judgements

### <a id="dh-0370"></a>DH-0370 The brand of an instance from its configuration

- Kind: choice
- Basis: Step 3.3. The CDS gives each brand its own issuer ([CDS: Multi-Brand Support][cds-multi-brand]) and sets no rule for how an instance learns its brand.
- Reason: The lab can then run several brands from one image, and a brand can change its host names without changing the data holder.

### <a id="dh-0371"></a>DH-0371 The brand directory is the one source of the brand name

- Kind: choice
- Basis: Step 3.3. [ADR 0023][adr-0023] puts the brand name in `brand.json` and does not say whether a setting can also supply it.
- Reason: A second source for the same name could disagree with the directory, and the brand's Register record has the same name.

### <a id="dh-0372"></a>DH-0372 The logo on the public base URI

- Kind: choice
- Basis: Step 3.3. The CDS makes `logoUri` mandatory for a data holder brand and does not say who serves the logo ([CDS: Register API schemas][cds-register-schemas]).
- Reason: A data recipient can then show the logo of the brand the consumer selects. The `logoUri` needs a fixed URL on the public base URI.

### <a id="dh-0373"></a>DH-0373 Brand settings whose names start with `DATA_HOLDER_BRAND`

- Kind: choice
- Basis: Step 3.3. [ADR 0023][adr-0023] requires two settings but does not name them.
- Reason: The other brand settings' names start with `DATA_HOLDER_BRAND`. `seed` needs the brand for its product catalogue, and it [validates the brand directory](#dh-0358).

### <a id="dh-0374"></a>DH-0374 The field name `brandName`, as on the Register

- Kind: choice
- Basis: Step 3.3. The Register names the brand name field `brandName` ([CDS: Register API schemas][cds-register-schemas]).
- Reason: The brand file uses the Register's field name, as a load file uses the CDS's names.

### <a id="dh-0375"></a>DH-0375 A catalogue with no products is valid

- Kind: choice
- Basis: Step 3.3. A brand on the Register without a `productBaseUri` has no product reference data endpoints ([CDS: Participant Endpoints][cds-participant-endpoints]).
- Reason: A user's brand that tests only authentication and authorisation needs no products.

### <a id="dh-0378"></a>DH-0378 Photo sizes that are sharp at a pixel ratio of 2

- Kind: choice
- Basis: Step 3.3. [ADR 0023][adr-0023] requires a minimum and a maximum width for each photo but does not state the numbers.
- Reason: The widths give a sharp photo on a screen with a pixel ratio of 2 at the layouts' size. The limits keep a preset brand with seven photos within one ConfigMap ([Kubernetes: ConfigMaps][k8s-configmap]).

### <a id="dh-0379"></a>DH-0379 The name of the preset brand for each name of its instance

- Kind: choice
- Basis: Step 3.3. The CDS sets no rule for the brand names of a mock data holder.
- Reason: Each instance then follows one naming pattern, and a second brand in the lab uses the same pattern.

### <a id="dh-0380"></a>DH-0380 Realistic names in the lab

- Kind: choice
- Basis: Step 3.3. Each Australian bank is an authorised deposit-taking institution and its own legal entity.
- Reason: A brand or legal entity named "Mock" or "Example" is not a realistic bank. A client under test in the lab then sees the names that a production data holder would use.

### <a id="dh-0381"></a>DH-0381 `.test` for an invented domain

- Kind: choice
- Basis: Step 3.2. `.test` is reserved for testing ([RFC 6761, section 6.2][rfc6761-test]), and `.example` is reserved too ([RFC 2606, section 2][rfc2606-tlds]).
- Reason: A name containing "Example" is not permitted, and a realistic domain such as one in `.com.au` could belong to a real business.

[support-white-label]: https://cdr-support.zendesk.com/hc/en-us/articles/900003938166
[cds-dh-calling-dr]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-holders-calling-data-recipients
[cds-participant-endpoints]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#participant-endpoints
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[cds-multi-brand]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#multi-brand-support-separate-issuers-for-data-holder-brands
[cds-product-categories]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#product-categories
[adr-0018]: ../../../docs/adr/0018-container-images-with-a-web-ui-build-stage.md
[adr-0023]: ../../../docs/adr/0023-give-the-brand-of-a-data-holder-as-a-strict-brand-directory.md
[wcag-1-4-3]: https://www.w3.org/TR/WCAG22/#contrast-minimum
[wcag-1-4-11]: https://www.w3.org/TR/WCAG22/#non-text-contrast
[k8s-configmap]: https://kubernetes.io/docs/concepts/configuration/configmap/
[k8s-atomic-writer]: https://github.com/kubernetes/kubernetes/blob/master/pkg/volume/util/atomic_writer.go
[rfc9649]: https://www.rfc-editor.org/rfc/rfc9649
[rfc6761-test]: https://www.rfc-editor.org/rfc/rfc6761#section-6.2
[rfc2606-tlds]: https://www.rfc-editor.org/rfc/rfc2606#section-2
