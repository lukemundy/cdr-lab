import { expectNoAxeViolations } from "@cdr-lab/ui/test/checks";
import { describe, expect, test } from "vitest";
import { page } from "vitest/browser";

import type { Bank } from "./api/client";
import {
  http,
  narrowWidth,
  presets,
  renderApp,
  serveSession,
  showPreset,
  worker,
} from "./test/app";

const wattleLogo =
  "data:image/svg+xml," +
  encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"/>');

function serveBanks(banks: Bank[]) {
  worker.use(
    http.get("/api/banks", ({ response }) =>
      response(200).json({ banks, accreditationNumber: "ADR-FRN-0001" }),
    ),
  );
}

const banks: Bank[] = [
  { bankBrandId: "harbour", brandName: "Harbour Bank" },
  { bankBrandId: "wattle", brandName: "Wattle Bank", logoPath: wattleLogo },
];

// Verifies: DR-0800
test("the home page has an action that opens the bank selection page", async () => {
  serveSession();
  serveBanks(banks);

  renderApp("/home");

  const action = page.getByRole("main").getByRole("link", { name: "Connect a bank" });
  await expect.element(action).toHaveAttribute("href", "/connect");
  await action.click();
  await expect
    .element(page.getByRole("heading", { level: 1, name: "Connect a bank" }))
    .toBeVisible();
});

// Verifies: DR-0801, DR-0722, DR-0723
test("the bank selection page lists each bank with its logo, or its initial with no logo", async () => {
  serveSession();
  serveBanks(banks);

  renderApp("/connect");

  const items = page.getByRole("main").getByRole("listitem");
  await expect.element(items.nth(1)).toBeVisible();
  expect(items.elements().map((item) => item.textContent)).toEqual([
    "HHarbour Bank",
    "Wattle Bank",
  ]);
  expect(items.nth(1).element().querySelector("img")?.getAttribute("src")).toBe(wattleLogo);
  expect(items.nth(0).element().querySelector("img")).toBeNull();
});

test("the bank selection page says when no bank is available", async () => {
  serveSession();
  serveBanks([]);

  renderApp("/connect");

  await expect.element(page.getByText("No bank is available now. Try again later.")).toBeVisible();
});

// Verifies: DR-0412
test("the bank selection page needs a session", async () => {
  renderApp("/connect");

  await expect.element(page.getByRole("heading", { level: 1, name: "Sign in" })).toBeVisible();
});

// Verifies: DR-0217, DR-0218
describe.each(presets)("with the preset $name", (preset) => {
  test("the bank selection page passes the accessibility checks and has no horizontal scroll at 320 CSS px", async () => {
    serveSession();
    serveBanks(banks);
    await showPreset(preset, "/connect");

    await expect.element(page.getByText("Wattle Bank")).toBeVisible();
    await expect.poll(() => document.title).toBe(`Connect a bank - ${preset.brandName}`);
    expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(narrowWidth);
    await expectNoAxeViolations(document.documentElement);
  });
});
