import { waitForEmails } from "@cdr-lab/web-platform/e2e/mail-sink";
import { expect, test } from "@playwright/test";

import { bank, connect, newCustomer } from "./connection";
import { newMemberWithDetails, password, signIn } from "./member";

// The wait for the copy of the logo can take one refresh of the Register.
test.describe.configure({ timeout: 120_000 });

// The receipt goes in the request of the callback and of the withdrawal, so it is in the mail sink when the page shows
// the result (services/datarecipient/design/notifications.md, DR-1299). The first email to the member is the email of
// the sign-up.
//
// Verifies: DR-1302
test("a member gets a CDR receipt of the connection and of the withdrawal", async ({ page }) => {
  const customer = await newCustomer();
  const address = await newMemberWithDetails(page);
  await signIn(page, address, password);
  await connect(page, bank, customer);

  const [consentReceipt] = await waitForEmails(address, 2);
  expect(consentReceipt?.subject).toMatch(/^Your CDR receipt from /);
  expect(consentReceipt?.text).toContain(`You connected ${bank}`);
  expect(consentReceipt?.text).toContain(`Bank: ${bank}`);
  expect(consentReceipt?.text).toMatch(
    /Transaction details:\r?\n- Incoming and outgoing transactions\r?\n- Amounts\r?\n- Dates/,
  );
  expect(consentReceipt?.text).toContain("You chose to share your data for 3 months (90 days).");
  expect(consentReceipt?.text).toMatch(
    /You agreed on \d{1,2} \w+ \d{4}, \d{1,2}:\d{2} [ap]m UTC\+1[01]\./,
  );
  expect(consentReceipt?.text).toContain("Select Stop sharing on the Data sharing page");
  expect(consentReceipt?.text).toMatch(/Review your data sharing: https:\/\/\S+\/data-sharing/);
  expect(consentReceipt?.text).not.toContain(customer.account);

  await page
    .getByRole("navigation", { name: "Main" })
    .getByRole("link", { name: "Data sharing" })
    .click();
  await page
    .getByRole("region", { name: "Current consents" })
    .getByRole("article", { name: bank })
    .getByRole("button", { name: "Stop sharing" })
    .click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Stop sharing" }).click();
  await expect(page.getByText(`You stopped sharing your data from ${bank}.`)).toBeVisible();

  const [withdrawalReceipt] = await waitForEmails(address, 3);
  expect(withdrawalReceipt?.subject).toMatch(/^Your CDR receipt from /);
  expect(withdrawalReceipt?.text).toContain(`You withdrew your consent for ${bank}`);
  expect(withdrawalReceipt?.text).toContain(
    "This ended your collection consent and your use consent.",
  );
  expect(withdrawalReceipt?.text).not.toContain("Select Stop sharing");
});
