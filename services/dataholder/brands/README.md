# Data holder brands

A data holder instance gets its brand from a brand directory. [ADR 0023](../../../docs/adr/0023-give-the-brand-of-a-data-holder-as-a-strict-brand-directory.md) defines the format. [The brand directory library](../../../pkg/platform/branddir/DESIGN.md) sets the rules that every lab brand directory follows, and [the brand area of the specification](../design/brand.md) covers the data holder's files and rules.

Each subdirectory here is a preset brand. The binary contains every preset, and each directory's name is the preset's name.

## Select a brand

Set exactly one of these settings for `dataholder api`, `dataholder serve` and `dataholder seed`:

| Setting | Value |
|---|---|
| `DATA_HOLDER_BRAND` | A preset brand's name |
| `DATA_HOLDER_BRAND_DIR` | The path to a mounted brand directory |

The directory's brand name must match the brand's `brandName` on the Register. `dataholder seed -if-empty` with no file loads the brand's catalogue.

## Add a brand

1. Make a directory with these files and no others:
   - `brand.json`: `{"brandName": "<the brand name>", "bsb": "<6 digits>", "layout": "<layout>"}`. The brand name has no control characters. The BSB applies to the accounts that a consumer opens on the online bank site. The layout is `meadow`, `ledger`, `horizon` or `updraft` ([the layout of the brand file](../design/brand.md#dh-0335)).
   - `tokens.json`: a copy of a preset `tokens.json` with the brand's values. Each colour is OKLCH, in the sRGB gamut. The first font of each font token (`body`, `code` and `heading`) is one of the data holder's fonts (the families in `web/packages/tokens/fonts.json`), and the other fonts are CSS generic families.
   - `logo.svg`: the logo, legible on the brand's `color.brand` (the page header) and on white (a data recipient's pages). `mark.svg`: a square symbol, legible on `color.hero`. Each file is 100 KiB or less, with an `svg` root element in the SVG namespace and a `viewBox`.
   - `logo.png`: the `logo.svg` logo for the email, legible on `color.brand` (the email header). It is 100 KiB or less, exactly 96 pixels high and at most 768 pixels wide, with the same aspect ratio as the `viewBox` of `logo.svg` (a tolerance of 2 %). See [Make logo.png](#make-logopng).
   - `products.json`: the catalogue, in the product load file format. Each product's `brand` is the brand name or a sub-brand label, for example `Wattle Bank Business`.

   - Optional photos for the online bank site, as static WebP images: `hero.webp` (256 KiB or less, 1200 to 2400 pixels wide, with the layout's aspect ratio: 4:3 for `meadow`, 21:9 for `ledger`, 3:1 for `horizon`, 1:1 for `updraft`), and `category-<anchor>.webp` for a CDS product category, for example `category-term-deposits.webp` (96 KiB or less, 800 to 1200 pixels wide, 4:3). A photo shows no logo. It can show text, but only text that the page also states. Where a photo is missing, the site shows a shape in the brand colour. See [Make the photos](#make-the-photos).

   - Optional `ATTRIBUTION.md`, 16 KiB or less: the source, author and licence of each photo. The data holder neither reads nor serves it. Each preset's attribution file names all of its photos.

   Each JSON file is 1 MiB or less, and the whole directory is 1 MiB or less. A file can be a symbolic link to a file in the directory, but not to a file outside it.
2. Check the contrast of the colours. The data holder does not check it at start-up. For a preset, `mise run test:web` checks it.
3. For a preset, put the directory here. For a user brand, mount the directory read-only into the container, and set `DATA_HOLDER_BRAND_DIR`.
4. Set the brand's `logoUri` on the Register to `<public base URI>/brand/logo.svg`.

When a rule fails, the data holder does not start, and its error names each failing file and rule.

## Make the photos

Any tool that crops an image and writes WebP can make the photos. The preset photos are [Unsplash](https://unsplash.com) photos under the [Unsplash License](https://unsplash.com/license), which permits copying and distribution. Each preset's `ATTRIBUTION.md` names every photo and its author. Each photo is a crop of the original to the slot size, made with ImageMagick:

```sh
magick original.jpg -auto-orient -resize 1000x750^ -gravity center -extent 1000x750 -strip -quality 74 category-term-deposits.webp
```

Lower the quality, or use the minimum width, until the file is under its limit. When a centre crop cuts the subject, change the gravity. Look at each photo before you commit it. A preset photo needs a licence that permits distribution, because the repository and the images distribute the presets to everyone.

## Make logo.png

Any tool that renders an SVG to a PNG 96 pixels high with a transparent background can make `logo.png`. The preset PNG files come from Chromium, through the web workspace's Playwright. To make them, run this from `web/` after `pnpm install`, with each brand's directory:

```sh
node --input-type=module -e '
import { chromium } from "playwright";
import { readFileSync } from "node:fs";
const dir = process.argv[1];
const svg = readFileSync(`${dir}/logo.svg`);
const [, , w, h] = svg.toString().match(/viewBox="([^"]+)"/)[1].split(/[\s,]+/).map(Number);
const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: Math.round((48 * w) / h), height: 48 }, deviceScaleFactor: 2 });
await page.setContent(`<body style="margin:0"><img style="display:block;width:100vw;height:100vh" src="data:image/svg+xml;base64,${svg.toString("base64")}">`);
await page.screenshot({ path: `${dir}/logo.png`, omitBackground: true });
await browser.close();
' ../services/dataholder/brands/wattle-bank
```

Look at the PNG before you commit it.

The data holder serves `/brand/logo.svg`, `/brand/mark.svg` and `/brand/styles.css` on its public base URI, and the online bank site also serves the photos at `/brand/<file name>`. The stylesheet sets the design system's custom properties (`--ds-*`) to the brand's values. The operator console also serves the logo, the mark and `/brand/console.css`, which sets only [the brand roles that the console uses](../design/operator-console.md#dh-1486), for example `--ds-color-brand` and `--ds-color-primary`. [The brand roles in a participant console](../../../web/packages/ui/design/tokens-and-brands.md#ui-0035) lists them all. The OTP email shows `logo.png` in a part of the email and uses the brand's colours in hex notation.

The lab runs the default preset brand, `wattle-bank` (`compose.yaml`).
