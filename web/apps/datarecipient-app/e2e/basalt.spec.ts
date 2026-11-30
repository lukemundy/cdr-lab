import { expectNoAxeViolations } from "@cdr-lab/web-platform/e2e/checks";
import { runs } from "@cdr-lab/web-platform/e2e/dataholder-lab";
import { expect, test, type Page } from "@playwright/test";

import { expectBrandLook } from "./brand";
import { bank, connect, newCustomer } from "./connection";
import { newMember, newMemberWithDetails, password, signIn } from "./member";

// The other browser tests run on sorrel only. This short test finds a part of the web app that ignores the colours of
// the dark brand basalt (services/datarecipient/design/deployment.md, DR-0622).
const baseURL = process.env.DATARECIPIENT_BASALT_WEB_APP_URL;
if (!baseURL)
  throw new Error("Set DATARECIPIENT_BASALT_WEB_APP_URL to the URL of the web app of basalt.");

test.use({ baseURL });

test.beforeEach(async () => {
  test.skip(!(await runs(baseURL)), "basalt does not run in this lab");
});

async function expectHeading(page: Page, name: string) {
  await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
}

// Verifies: DR-0622, DR-0128, DR-0129
test("basalt has its name, its logo, its colours and its dark colour scheme", async ({ page }) => {
  await expectBrandLook(page, "/");

  const logo = page.locator("img.app-logo");
  await expect(logo).toHaveAttribute("alt", "Basalt");
  await expect
    .poll(() => logo.evaluate((image: HTMLImageElement) => image.naturalWidth))
    .toBeGreaterThan(0);
  await expect(page.getByRole("contentinfo")).toContainText(
    "Basalt never needs your bank password.",
  );
  expect(await page.evaluate(() => getComputedStyle(document.documentElement).colorScheme)).toBe(
    "dark",
  );

  await page.goto("/cdr-policy");
  await expect(page).toHaveTitle("CDR policy - Basalt");
});

// Verifies: DR-0622
for (const [path, heading] of [
  ["/", "See all your bank accounts in one place."],
  ["/sign-up", "Sign up"],
  ["/sign-in", "Sign in"],
  ["/privacy-policy", "Privacy policy"],
  ["/cdr-policy", "CDR policy"],
] as const) {
  test(`the page ${path} of basalt passes the automated accessibility checks`, async ({ page }) => {
    await page.goto(path);
    await expectHeading(page, heading);
    await expectNoAxeViolations(page);
  });
}

// Verifies: DR-0622
test("the member pages of basalt pass the automated accessibility checks", async ({ page }) => {
  await signIn(page, await newMember(page), password);
  await expectHeading(page, "Your details");
  await expectNoAxeViolations(page);

  await signIn(page, await newMemberWithDetails(page), password);
  await expectHeading(page, "Your banks");
  await expectNoAxeViolations(page);

  await page.goto("/data-sharing");
  await expectHeading(page, "Data sharing");
  await expectNoAxeViolations(page);
});

// Verifies: DR-1153
test("basalt shows each bank logo on a white plate", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page, await newMemberWithDetails(page), password);
  await page.getByRole("main").getByRole("link", { name: "Connect a bank" }).click();
  await expectHeading(page, "Connect a bank");

  // A bank that started after basalt gets its logo at the next refresh of the Register, which is 1 minute in the lab.
  const logo = page.getByRole("main").locator("img.bank-logo").first();
  await expect(async () => {
    await page.reload();
    await expect(logo).toBeVisible({ timeout: 1000 });
  }).toPass({ timeout: 90_000 });
  await expect(logo).toHaveCSS("background-color", "rgb(255, 255, 255)");
  await expectNoAxeViolations(page);
});

// Verifies: DR-1211, DR-1312
test("the dashboard of basalt with one current consent, its withdrawal dialog and the printable page pass the automated checks", async ({
  page,
}) => {
  // The wait for the copy of the logo can take one refresh of the Register.
  test.setTimeout(120_000);
  const customer = await newCustomer();
  await signIn(page, await newMemberWithDetails(page), password);
  await connect(page, bank, customer);

  await page.goto("/data-sharing");
  await expectHeading(page, "Data sharing");
  const consent = page
    .getByRole("region", { name: "Current consents" })
    .getByRole("article", { name: bank });
  await expect(consent).toBeVisible();
  await expectNoAxeViolations(page);

  await consent.getByRole("button", { name: "Stop sharing" }).click();
  const dialog = page.getByRole("alertdialog", { name: `Stop sharing your data from ${bank}?` });
  await expect(dialog).toBeVisible();
  await expectNoAxeViolations(page);
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(dialog).toBeHidden();

  // The printable page of the records of the dark brand passes the checks, and on paper it has dark text.
  await page
    .getByRole("region", { name: "Your records" })
    .getByRole("link", { name: "Print records" })
    .click();
  await expectHeading(page, "Your records");
  await expect(page.getByRole("region", { name: bank }).locator(".record").first()).toBeVisible();
  await expectNoAxeViolations(page);
  await page.emulateMedia({ media: "print" });
  await expect(page.locator(".app-header")).toBeHidden();
  await expect(page.getByRole("heading", { level: 1, name: "Your records" })).toHaveCSS(
    "color",
    "rgb(0, 0, 0)",
  );
  await expect(page.locator(".record").first()).toHaveCSS("color", "rgb(0, 0, 0)");
});
