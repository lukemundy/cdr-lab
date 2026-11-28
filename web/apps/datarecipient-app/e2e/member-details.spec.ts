import { expectNoAxeViolations } from "@cdr-lab/web-platform/e2e/checks";
import { expect, test, type Page } from "@playwright/test";

import { newMember, password, signIn } from "./member";

const field = (page: Page, label: string) =>
  page.getByRole("main").getByLabel(label, { exact: true });

// Verifies: DR-0321, DR-0409, DR-0320, DR-0323, DR-0326, DR-0341, DR-0342, DR-0344, DR-0322, DR-0221, DR-0218
test("a new member gives the details before the home page, and corrects them later", async ({
  page,
}) => {
  const address = await newMember(page);
  await signIn(page, address, password);

  await expect(page.getByRole("heading", { level: 1, name: "Your details" })).toBeVisible();
  await page.goto("/home");
  await expect(page.getByRole("heading", { level: 1, name: "Your details" })).toBeVisible();
  await expect(page.getByRole("region", { name: "Why we ask for your details" })).toBeVisible();
  await expectNoAxeViolations(page);

  await field(page, "Given names").fill("Alex");
  await page.getByRole("checkbox", { name: "I have only one name" }).check();
  await expect(field(page, "Family name")).toBeHidden();
  await field(page, "Date of birth").fill("2015-07-23");
  await field(page, "Mobile number").fill("0412 345 678");
  await field(page, "Street number").fill("PO Box 12");
  await field(page, "Street name").fill("Example Street");
  await field(page, "Suburb").fill("Sampletown");
  await field(page, "State or territory").selectOption("NSW");
  await field(page, "Postcode").fill("5000");
  await expect(
    page.getByText("Check your postcode. A postcode in NSW does not usually start with 5."),
  ).toBeVisible();
  await page.getByRole("button", { name: "Save details" }).click();

  const summary = page.getByRole("alert");
  await expect(
    summary.getByRole("link", { name: "You must be 18 or older to be a member" }),
  ).toBeVisible();
  await expect(
    summary.getByRole("link", { name: /PO Box, GPO Box, Locked Bag or Private Bag/ }),
  ).toBeVisible();
  await expect(field(page, "Date of birth")).toHaveAttribute("aria-invalid", "true");
  await expectNoAxeViolations(page);

  await field(page, "Date of birth").fill("1990-03-15");
  await field(page, "Street number").fill("12");
  await page.getByRole("button", { name: "Save details" }).click();

  await expect(page.getByRole("heading", { level: 1, name: "Your banks" })).toBeVisible();

  await page.getByRole("banner").getByRole("link", { name: "Your details" }).click();
  await expect(field(page, "Mobile number")).toHaveValue("+61412345678");
  await expect(field(page, "Postcode")).toHaveValue("5000");
  await field(page, "Postcode").fill("2000");
  await page.getByRole("button", { name: "Save details" }).click();
  await expect(page.getByText("We saved your details.")).toBeVisible();

  await page.reload();
  await expect(field(page, "Postcode")).toHaveValue("2000");
  await expect(page.getByRole("checkbox", { name: "I have only one name" })).toBeChecked();
});
