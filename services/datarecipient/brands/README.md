# Data recipient brands

A data recipient instance gets its brand from a brand directory in the data holder format. [The brand directory library](../../../pkg/platform/branddir/DESIGN.md) sets the rules that every lab brand directory follows, and [the brand area of the specification](../design/brand.md) defines the data recipient's files and rules.

Each subdirectory here is a preset brand. The binary contains each preset, and the directory name is the preset name. `sorrel` is the default preset brand.

## Add a brand

1. Make a directory with these files, and no other files:
   - `brand.json`: `{"brandName": "<the brand name>"}`. The brand name has no control characters, and it is the brand's `brandName` on the Register.
   - `tokens.json`: a copy of a preset `tokens.json`, with the brand's values. Each colour is OKLCH, in the sRGB gamut. The first font of each font token is a design system font (the families in `web/packages/tokens/fonts.json`), and the other fonts are CSS generic families.
   - `logo.svg`: the logo, legible on the brand's `color.brand` (the header) and on white. `mark.svg`: a square symbol, legible on `color.hero`. Each one is 100 KiB or less, with an `svg` root element in the SVG namespace and a `viewBox`.
   - `logo.png`: the logo from `logo.svg`, for the emails, legible on `color.brand`. It is 100 KiB or less, exactly 96 pixels high and 768 pixels wide or less, with the aspect ratio of the `viewBox` of `logo.svg` (2 % tolerance). The data holder brands README explains [how to make it](../../dataholder/brands/README.md#make-logopng).
   - Optional photos, as WebP images that are not animated:
     - `hero.webp`: the landing page. 256 KiB or less, 1200 to 2400 pixels wide, 4:3.
     - `access.webp`: the sign-up, sign-in and password reset pages. 160 KiB or less, 800 to 1600 pixels wide, 4:5.

     The data holder brands README explains [how to make the photos](../../dataholder/brands/README.md#make-the-photos).
   - Optional `ATTRIBUTION.md`, 16 KiB or less: each photo's source, author and licence. The data recipient does not read or serve it.

   Each JSON file is 1 MiB or less, and the whole directory is 1 MiB or less.
2. Check the contrast of the colours. A brand with a page background of OKLCH lightness less than 0.5 is a dark brand, and it needs a lighter raised surface and dark status colours ([dark brands](../../../web/packages/ui/design/tokens-and-brands.md#ui-0051)). The data recipient does not check them at start-up. For a preset, `mise run test:web` checks them.
3. For a preset, put the directory here.

When a rule fails, the data recipient does not start, and its error names each failing file and rule.
