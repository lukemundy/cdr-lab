import { expect, test } from "@playwright/test";

// Verifies: DR-0214, DR-0223, DR-1209
test("a consumer sees what the app does, the statements and the two policies", async ({ page }) => {
  await page.goto("/");

  await expect(
    page.getByRole("heading", { level: 1, name: "See all your bank accounts in one place." }),
  ).toBeVisible();
  await expect(page.getByRole("main").getByRole("link", { name: "Sign up" })).toBeVisible();
  const photo = page.locator("main img.landing-photo");
  await expect(photo).toHaveAttribute("src", "/brand/hero.webp");
  await expect
    .poll(() => photo.evaluate((image: HTMLImageElement) => image.naturalWidth))
    .toBeGreaterThan(0);

  const footer = page.getByRole("contentinfo");
  await expect(footer).toContainText("Sorrel never needs your bank password.");
  await expect(footer).toContainText("Sorrel is a demonstration and not a real service.");

  await footer.getByRole("link", { name: "Privacy policy" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Privacy policy" })).toBeVisible();
  await page.getByRole("contentinfo").getByRole("link", { name: "CDR policy" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "CDR policy" })).toBeVisible();
  await expect(page.getByRole("main")).toContainText("send an email to cdr@sorrel.test");
});

// Verifies: DR-0217
for (const path of ["/", "/privacy-policy", "/cdr-policy"]) {
  test(`the page ${path} has no horizontal scroll at 320 CSS px`, async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 800 });
    await page.goto(path);

    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      320,
    );
  });
}

test("a direct link to a policy opens the policy", async ({ page }) => {
  await page.goto("/cdr-policy");

  await expect(page.getByRole("heading", { level: 1, name: "CDR policy" })).toBeVisible();
  await expect(page).toHaveTitle("CDR policy - Sorrel");
});
