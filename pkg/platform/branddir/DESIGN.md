# Brand directory library

The brand directory library reads and validates a lab service's brand directory, and serves the brand's logo, mark and styles. It defines the files and rules that every brand directory shares. The data holder and the data recipient use it. Each service supplies its own files, the fields of its brand file and their rules.

## Context

```mermaid
flowchart LR
  user["Lab user<br>[Person]"]
  browser["Browser<br>[External system]"]
  service["Lab service<br>[External system]"]
  library["Brand directory library<br>[System]"]

  user -- "Supplies a brand directory<br>Files" --> library
  service -- "Supplies its files and their rules<br>Go calls" --> library
  browser -- "Fetches the logo, mark and styles<br>HTTP or HTTPS" --> library

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class user person
  class library system
  class browser,service external
```

## Library specifications

| Library | Specification |
|---|---|
| `pkg/platform/asset` | [Fixed file library](../asset/DESIGN.md) |

## Goals

- One brand directory format for every lab service that shows a brand.
- An invalid brand directory stops the service at start-up, with an error that names each failing file and rule.

## Non-goals

- A service's own files, the fields of its brand file and their rules, for example the data holder's product catalogue. The service's specification covers them.
- The paths and listeners of the brand files. The service's specification covers them.
- The contrast of a brand's colours. The [design system](../../../web/packages/ui/design/tokens-and-brands.md#ui-0013) sets the rule, and the web workspace tests check each preset brand.
- How a service selects the brand directory, and its preset brands.

## Files of a brand directory

- <a id="brand-0001"></a>**BRAND-0001** `tokens.json` is required. It holds the brand's values for the design system's semantic colour roles, body font, heading font and radius, in the design system's token format, with literal values only. ([what a brand can change](../../../web/packages/ui/design/tokens-and-brands.md#ui-0031); [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0002"></a>**BRAND-0002** `logo.svg` is required. It is the logo, legible on the brand colour of the page header and on white. ([the logo on the brand colour and on white](../../../web/packages/ui/design/consumer-pages.md#ui-0363))
- <a id="brand-0003"></a>**BRAND-0003** `logo.png` is required. It is the logo from `logo.svg` as a PNG image for an email, legible on the brand colour of the email header. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0004"></a>**BRAND-0004** `mark.svg` is required. It is a square brand symbol for small sizes. ([a brand can change the logo](../../../web/packages/ui/design/tokens-and-brands.md#ui-0031))
- <a id="brand-0005"></a>**BRAND-0005** `ATTRIBUTION.md` is optional. It records the source, author and licence of each photo, and is 16 KiB or less. The service does not read or serve it. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0025"></a>**BRAND-0025** A service adds its own required and optional files to the brand directory and sets a size limit for each file. For example, the data holder adds `products.json`. ([Judgement: one brand directory format for each lab service](#brand-0033))
- <a id="brand-0026"></a>**BRAND-0026** The brand file `brand.json` is required. It contains the field `brandName` and the fields that the service adds. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: one brand directory format for each lab service](#brand-0033))
- <a id="brand-0006"></a>**BRAND-0006** The `brandName` has 1 to 200 characters and is not only white space. ([CDS: Register API schemas][cds-register-schemas])
- <a id="brand-0007"></a>**BRAND-0007** The `brandName` contains no control character. For example, the library refuses a brand name with a line break. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0008"></a>**BRAND-0008** `tokens.json` contains every brand token of the design system. A missing token is an error. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])

## Validation of the brand directory

- <a id="brand-0009"></a>**BRAND-0009** A JSON file in the brand directory contains only the fields in the contract. The library refuses an unknown field, and a file that the contract does not name. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0010"></a>**BRAND-0010** The brand directory contract has no format version. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0011"></a>**BRAND-0011** The library ignores every directory entry whose name starts with `..`. For example, it ignores the `..data` entry in a ConfigMap volume. ([Kubernetes: atomic_writer.go][k8s-atomic-writer]; [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0012"></a>**BRAND-0012** A brand's body font and heading font are each one of the design system's fixed set of fonts. A brand with a different font is a change to the design system. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0013"></a>**BRAND-0013** Each colour in `tokens.json` is in the sRGB gamut. ([colour values in OKLCH](../../../web/packages/ui/design/tokens-and-brands.md#ui-0012))
- <a id="brand-0014"></a>**BRAND-0014** Each SVG file is well-formed XML with an `svg` root element in the SVG namespace and a `viewBox`. It is 100 KiB or less. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023]; [Judgement: SVG files in the SVG namespace, and a square mark](#brand-0030))
- <a id="brand-0015"></a>**BRAND-0015** `mark.svg` has a square `viewBox`. ([Judgement: SVG files in the SVG namespace, and a square mark](#brand-0030))
- <a id="brand-0016"></a>**BRAND-0016** `logo.png` is a valid PNG image of 100 KiB or less. It is exactly 96 pixels high and 768 pixels wide or less. ([Judgement: a `logo.png` 96 pixels high and at most 768 pixels wide](#brand-0031))
- <a id="brand-0017"></a>**BRAND-0017** The aspect ratio of `logo.png` equals the aspect ratio of the `viewBox` of `logo.svg`, within a tolerance of 2 %. The aspect ratio is the width divided by the height. ([Judgement: a `logo.png` 96 pixels high and at most 768 pixels wide](#brand-0031))
- <a id="brand-0018"></a>**BRAND-0018** Each JSON file is 1 MiB or less. ([Kubernetes: ConfigMaps][k8s-configmap]; [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0019"></a>**BRAND-0019** Each photo is a WebP image that is not animated. The service sets each photo's size limit, width and aspect ratio. ([RFC 9649][rfc9649]; [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0020"></a>**BRAND-0020** The library reads each image's size, and each photo's animation flag, from the file header before it decodes the image. ([RFC 9649][rfc9649]; [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0021"></a>**BRAND-0021** The brand directory, including the service's files, is 1 MiB or less in total. ([Kubernetes: ConfigMaps][k8s-configmap]; [Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])
- <a id="brand-0022"></a>**BRAND-0022** When a brand directory rule fails, the library returns one error that names each failing file and rule, including the service's rules. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023])

## Brand files

- <a id="brand-0023"></a>**BRAND-0023** The brand stylesheet sets the design system's custom properties under the selector `:root:root`, so the order of stylesheets on a page has no effect. A service can serve a stylesheet with only some of the properties. ([a brand is a set of values for the brand modifier](../../../web/packages/ui/design/tokens-and-brands.md#ui-0030))
- <a id="brand-0034"></a>**BRAND-0034** The brand stylesheet sets `color-scheme: dark` when the brand is [a dark brand](../../../web/packages/ui/design/tokens-and-brands.md#ui-0037), and `color-scheme: light` for every other brand. The brand directory has no field for the colour scheme. ([the colour scheme of the brand](../../../web/packages/ui/design/tokens-and-brands.md#ui-0039); [Judgement: the colour scheme from the lightness of the page](../../../web/packages/ui/design/tokens-and-brands.md#ui-0067))
- <a id="brand-0035"></a>**BRAND-0035** The brand stylesheet sets `--ds-color-logo-plate` to white when the brand is [a dark brand](../../../web/packages/ui/design/tokens-and-brands.md#ui-0037), and to `transparent` for every other brand. ([the logo of a bank on white](../../../web/packages/ui/design/consumer-pages.md#ui-0363); [Judgement: a white plate for a bank logo in a dark brand](../../../services/datarecipient/design/participation.md#dr-1154))
- <a id="brand-0024"></a>**BRAND-0024** A response that carries a brand SVG file does not permit scripts, even when a browser opens its URL directly. ([MDN: CSP sandbox][mdn-csp-sandbox]; [Judgement: no script in an SVG file of the brand](#brand-0032))

## Judgements

### <a id="brand-0030"></a>BRAND-0030 SVG files in the SVG namespace, and a square mark

- Kind: choice
- Basis: Step 3.3. [ADR 0023][adr-0023] defines the SVG structure, and the design system shows the mark in a row of the hero ([the row of the hero](../../../web/packages/ui/design/consumer-pages.md#ui-0365)).
- Reason: A browser does not show an SVG file without the SVG namespace as an image, and a `viewBox` that is not square cannot produce a square mark.

### <a id="brand-0031"></a>BRAND-0031 A `logo.png` 96 pixels high and at most 768 pixels wide

- Kind: choice
- Basis: Step 3.3. [ADR 0023][adr-0023] requires a fixed height, a maximum width and the aspect ratio of `logo.svg`, but does not set the numbers.
- Reason: An email shows the logo 48 CSS px high, and 96 pixels gives a sharp image on a screen with a pixel ratio of 2. A width of 768 pixels (an aspect ratio of 8) is more than any preset logo needs, and the size limit matches the SVG files' limit. The tolerance allows for rounding the width to a whole pixel.

### <a id="brand-0032"></a>BRAND-0032 No script in an SVG file of the brand

- Kind: choice
- Basis: Step 3.2. A browser runs a script in an SVG file that it opens directly ([MDN: CSP sandbox][mdn-csp-sandbox]).
- Reason: A user's brand directory can contain an SVG file with a script. The sandbox stops the script even outside the pages.

### <a id="brand-0033"></a>BRAND-0033 One brand directory format for each lab service

- Kind: choice
- Basis: Step 3.3. The CDS defines each brand's name and logo on the Register ([CDS: Register API schemas][cds-register-schemas]), and says nothing about how the software obtains them. The data holder takes its brand from a strict brand directory ([ADR 0023][adr-0023]).
- Reason: One format with the same rules is the least complex for a lab user who creates brands for more than one kind of service. Each service adds only the files that its brand needs.

## Withdrawn

None.

[adr-0023]: ../../../docs/adr/0023-give-the-brand-of-a-data-holder-as-a-strict-brand-directory.md
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[k8s-atomic-writer]: https://github.com/kubernetes/kubernetes/blob/master/pkg/volume/util/atomic_writer.go
[k8s-configmap]: https://kubernetes.io/docs/concepts/configuration/configmap/
[mdn-csp-sandbox]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy/sandbox
[rfc9649]: https://www.rfc-editor.org/rfc/rfc9649
