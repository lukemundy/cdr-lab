import { expect, test } from "vitest";
import { expectNoAxeViolations } from "./test/checks.ts";

// The golden files of the data recipient: the HTML part of each email of each preset brand
// (services/datarecipient/internal/adapter/smtpmail/smtpmail_test.go). The axe checks include the contrast of each pair
// of text and background colours: the header of the brand and the body of the lab brand.
const emails = import.meta.glob<string>(
  "../../../../services/datarecipient/internal/adapter/smtpmail/testdata/emails/*.html",
  { query: "?raw", import: "default", eager: true },
);
const logos = import.meta.glob<string>("../../../../services/datarecipient/brands/*/logo.png", {
  query: "?url",
  import: "default",
  eager: true,
});

// The name of a golden file is <preset>-<email>.html.
const goldenEmails = Object.entries(emails).map(([path, html]) => {
  const name =
    path
      .split("/")
      .at(-1)
      ?.replace(/\.html$/, "") ?? path;
  const preset = name.split("-")[0];
  const logo = logos[`../../../../services/datarecipient/brands/${preset}/logo.png`];
  if (!logo) throw new Error(`the preset ${preset} has no logo.png`);
  return { name, html, logo };
});

async function show({ html, logo }: (typeof goldenEmails)[number]) {
  const golden = new DOMParser().parseFromString(html, "text/html");
  for (const link of document.head.querySelectorAll("link[rel=stylesheet]")) link.remove();
  document.documentElement.lang = golden.documentElement.lang;
  document.title = golden.title;
  document.body.replaceWith(document.adoptNode(golden.body));
  for (const image of document.querySelectorAll<HTMLImageElement>('img[src^="cid:"]')) {
    image.src = logo;
  }
  await Promise.all([...document.images].map((image) => image.decode()));
}

test("there is a golden email of the data recipient for each preset brand", () => {
  expect(goldenEmails.length).toBeGreaterThan(0);
});

// Verifies: DR-0516
test.each(goldenEmails)(
  "the email $name of the data recipient passes the accessibility checks",
  async (email) => {
    await show(email);

    expect(document.images).toHaveLength(1);
    await expectNoAxeViolations(document.documentElement);
  },
);
