import { expectNoAxeViolations } from "@cdr-lab/ui/test/checks";
import { describe, expect, test } from "vitest";
import { page } from "vitest/browser";

import {
  http,
  narrowWidth,
  presets,
  renderApp,
  serveBrand,
  serveSession,
  showPreset,
  wideWidth,
  worker,
} from "./test/app";

const pages = [
  {
    url: "/",
    title: "Home",
    heading: "See all your bank accounts in one place.",
  },
  { url: "/privacy-policy", title: "Privacy policy", heading: "Privacy policy" },
  { url: "/cdr-policy", title: "CDR policy", heading: "CDR policy" },
  { url: "/sign-up", title: "Sign up", heading: "Sign up" },
  { url: "/sign-up/check-email", title: "Check your email", heading: "Check your email" },
  { url: "/verify-email#token=abc", title: "Set your password", heading: "Set your password" },
  { url: "/verify-email", title: "Set your password", heading: "This link does not work" },
  { url: "/sign-in", title: "Sign in", heading: "Sign in" },
  { url: "/reset-password", title: "Reset your password", heading: "Reset your password" },
  {
    url: "/new-password#token=abc",
    title: "Choose a new password",
    heading: "Choose a new password",
  },
  { url: "/new-password", title: "Choose a new password", heading: "This link does not work" },
  { url: "/unknown", title: "Page not found", heading: "Page not found" },
];

test("there are preset brands", () => {
  expect(presets.length).toBeGreaterThan(0);
});

// Verifies: DR-0217, DR-0218
describe.each(presets)("with the preset $name", (preset) => {
  test.each(pages)(
    "the $title page passes the accessibility checks and has no horizontal scroll at 320 CSS px",
    async ({ url, title, heading }) => {
      await showPreset(preset, url);

      await expect.element(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
      await expect.poll(() => document.title).toBe(`${title} - ${preset.brandName}`);
      expect(window.innerWidth).toBe(narrowWidth);
      expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(narrowWidth);
      await expectNoAxeViolations(document.documentElement);
    },
  );

  test("the home page passes the accessibility checks and has no horizontal scroll at 320 CSS px", async () => {
    serveSession();
    await showPreset(preset, "/home");

    await expect.element(page.getByRole("heading", { level: 1, name: "Your banks" })).toBeVisible();
    expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(narrowWidth);
    await expectNoAxeViolations(document.documentElement);
  });

  test("the member details page passes the accessibility checks and has no horizontal scroll at 320 CSS px", async () => {
    serveSession();
    await showPreset(preset, "/member-details");

    await expect
      .element(page.getByRole("heading", { level: 1, name: "Your details" }))
      .toBeVisible();
    await expect.poll(() => document.title).toBe(`Your details - ${preset.brandName}`);
    expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(narrowWidth);
    await expectNoAxeViolations(document.documentElement);
  });

  test("the landing page passes the accessibility checks at 1280 CSS px", async () => {
    await page.viewport(wideWidth, 900);
    await showPreset(preset, "/");

    await expect.element(page.getByRole("heading", { level: 1 })).toBeVisible();
    expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(wideWidth);
    await expectNoAxeViolations(document.documentElement);
  });
});

// Verifies: DR-0220, DR-0223, DR-0224, DR-0225
test.each(pages)(
  "the $title page has the logo of the brand, and the footer with the two statements and the two policies",
  async ({ url }) => {
    renderApp(url);

    await expect
      .element(page.getByRole("banner").getByRole("img", { name: "Fernleaf" }))
      .toHaveAttribute("src", "/brand/logo.svg");
    const footer = page.getByRole("contentinfo");
    await expect
      .element(footer)
      .toHaveTextContent(
        "Fernleaf never needs your bank password. Never share your bank password with anyone." +
          "Fernleaf is a demonstration and not a real service. Give only invented details." +
          "Privacy policyCDR policy",
      );
    const links = footer.getByRole("link").elements();
    expect(links.map((link) => link.getAttribute("href"))).toEqual([
      "/privacy-policy",
      "/cdr-policy",
    ]);
  },
);

test("the pages say This app when the data recipient gives no brand", async () => {
  worker.use(http.untyped.get("/api/brand", () => Response.error()));

  renderApp("/");

  await expect
    .poll(() => document.querySelector("footer")?.textContent)
    .toContain("This app never needs your bank password.");
  await expect.poll(() => document.title).toBe("Home - This app");
});

// Verifies: DR-0214
test("the landing page has the hero photo, a sign-up action and a sign-in link", async () => {
  serveBrand({ brandName: "Fernleaf", photos: ["hero.webp"], contactEmail: "cdr@fernleaf.test" });

  renderApp("/");

  const main = page.getByRole("main");
  await expect
    .element(main.getByRole("link", { name: "Sign up" }))
    .toHaveAttribute("href", "/sign-up");
  await expect
    .element(main.getByRole("link", { name: "Sign in" }))
    .toHaveAttribute("href", "/sign-in");
  await expect
    .poll(() => document.querySelector("main img.landing-photo")?.getAttribute("src"))
    .toBe("/brand/hero.webp");
});

test("the landing page shows a shape in place of the photo of a brand with no hero photo", async () => {
  renderApp("/");

  await expect.element(page.getByRole("heading", { level: 1 })).toBeVisible();
  expect(document.querySelector("main [data-photo-placeholder]")).not.toBeNull();
  expect(document.querySelector('main img[src="/brand/hero.webp"]')).toBeNull();
});

const box = (selector: string) =>
  document.querySelector(selector)?.getBoundingClientRect() ?? new DOMRect();

// Verifies: DR-0216
test("the photo is below the text on a phone and next to the text on a wide screen", async () => {
  renderApp("/");
  await expect.element(page.getByRole("heading", { level: 1 })).toBeVisible();

  expect(box(".landing-photo").top).toBeGreaterThanOrEqual(box(".landing-text").bottom);

  await page.viewport(wideWidth, 900);

  await expect
    .poll(() => box(".landing-photo").left)
    .toBeGreaterThanOrEqual(box(".landing-text").right);
});

// Verifies: DR-0226, DR-0228
test.each([
  { url: "/privacy-policy", other: "CDR policy" },
  { url: "/cdr-policy", other: "privacy policy" },
])(
  "the policy at $url starts with the demonstration statement and links to the other policy",
  async ({ url, other }) => {
    renderApp(url);

    const main = page.getByRole("main");
    await expect
      .element(
        main.getByText(
          /^Fernleaf is a demonstration and not a real service\. This policy is invented text\./,
        ),
      )
      .toBeVisible();
    const first = document.querySelector("main h1 + p");
    expect(first?.textContent).toMatch(/This policy is invented text/);
    await expect.element(main.getByRole("link", { name: other })).toBeVisible();
  },
);

// Verifies: DR-0227, DR-1206
test("the privacy policy covers each item of APP 1.4", async () => {
  renderApp("/privacy-policy");

  const headings = page.getByRole("main").getByRole("heading", { level: 2 });
  await expect.element(headings.first()).toBeVisible();
  expect(headings.elements().map((heading) => heading.textContent)).toEqual([
    "The personal information that we collect",
    "How we collect and keep it",
    "Why we collect it",
    "See and correct your information",
    "Make a complaint",
    "Disclosure to other countries",
  ]);
  await expect
    .poll(() => document.querySelector("main")?.textContent)
    .toContain("cdr@fernleaf.test");
});

// Verifies: DR-1206, DR-1207, DR-1208
test("the CDR policy gives the two methods of withdrawal, the consequences and the request for records", async () => {
  renderApp("/cdr-policy");

  const main = page.getByRole("main");
  await expect.element(main.getByRole("heading", { level: 2, name: "Stop sharing" })).toBeVisible();
  await expect.poll(() => main.element().textContent).toContain("cdr@fernleaf.test");
  const text = main.element().textContent ?? "";
  for (const required of [
    "Select Stop sharing on the Data sharing page",
    "send an email to cdr@fernleaf.test",
    "as soon as we can, and within 2 business days",
    "We stop the collection of data from the bank at once.",
    "We delete the accounts, the balances and the transactions that we collected from the bank, within 1 hour.",
    "We tell the bank to stop the sharing.",
    "To see the accounts again, connect the bank again with a new consent.",
    "ask us for copies of the records of your consents and of our collections of your data, at no cost",
  ]) {
    expect(text).toContain(required);
  }
  expect(text).not.toContain("privacy@");
});
