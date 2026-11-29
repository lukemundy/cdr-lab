import { randomUUID } from "node:crypto";

import { definitionOf, expectNoAxeViolations } from "@cdr-lab/web-platform/e2e/checks";
import {
  createAccount,
  createCustomer,
  createTransaction,
  type Customer,
  uniqueAccountNumber,
} from "@cdr-lab/web-platform/e2e/dataholder-lab";
import { waitForEmails } from "@cdr-lab/web-platform/e2e/mail-sink";
import { expect, test, type Page } from "@playwright/test";

import { newMemberWithDetails, password, signIn } from "./member";

const bank = "Wattle Bank";

// The wait for the copy of the logo can take one refresh of the Register.
test.describe.configure({ timeout: 120_000 });

const hourAgo = (hours: number) => new Date(Date.now() - hours * 60 * 60 * 1000).toISOString();

// The bank of the lab has no seed customers, so each test makes its own customer at wattle-bank, with one open
// account with two transactions, and its own member. All data is invented. The test runs also in CI, where the lab
// has no conformance data.
async function newCustomer(): Promise<Customer & { account: string }> {
  const customer = await createCustomer({
    firstName: "Alex",
    lastName: "Citizen",
    emailAddress: `e2e-${randomUUID()}@example.test`,
  });
  const account = `Everyday ${randomUUID().slice(0, 8)}`;
  const accountId = await createAccount(customer.customerNumber, {
    displayName: account,
    productCategory: "TRANS_AND_SAVINGS_ACCOUNTS",
    productName: "Everyday Account",
    bsb: "372100",
    accountNumber: uniqueAccountNumber(),
  });
  // The times are some hours ago, so that they are in the default period of the bank also with a small clock skew.
  await createTransaction(customer.customerNumber, accountId, {
    type: "TRANSFER_INCOMING",
    status: "POSTED",
    description: "Salary",
    amount: "2500.00",
    reference: "Pay",
    postingDateTime: hourAgo(3),
  });
  await createTransaction(customer.customerNumber, accountId, {
    type: "PAYMENT",
    status: "POSTED",
    description: "Corner Cafe",
    amount: "-4.50",
    reference: "Card",
    postingDateTime: hourAgo(2),
  });
  return { ...customer, account };
}

// otpOf reads the one-time password from the newest email to the customer.
async function otpOf(customer: Customer, count: number): Promise<string> {
  const [email] = await waitForEmails(customer.emailAddress, count);
  const otp = /one-time password is ([0-9]{6})\./.exec(email?.text ?? "")?.[1];
  if (!otp) throw new Error(`The email has no one-time password:\n${email?.text}`);
  return otp;
}

// giveConsent goes from the home page to the page of the bank, with the transactions and a sharing period of 90 days.
async function giveConsent(page: Page) {
  await page.getByRole("main").getByRole("link", { name: "Connect a bank" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Connect a bank" })).toBeVisible();

  const item = page.getByRole("main").getByRole("link", { name: bank });
  // The copy of the logo is on the origin of the web app, and it loads (DR-0721, DR-0722). A bank that started after
  // the data recipient gets its copy at the next refresh of the Register, which is 1 minute in the lab.
  const logo = item.locator("img.bank-logo");
  await expect(async () => {
    await page.reload();
    await expect(logo).toHaveAttribute("src", /^\/bank-logos\/[\w-]+$/, { timeout: 1000 });
    await expect
      .poll(() => logo.evaluate((img: HTMLImageElement) => img.naturalWidth), { timeout: 2000 })
      .toBeGreaterThan(0);
  }).toPass({ timeout: 90_000 });
  await item.click();

  await expect(page.getByRole("heading", { level: 1, name: `Connect ${bank}` })).toBeVisible();
  await expect(page.getByRole("checkbox", { name: "Transaction details" })).not.toBeChecked();
  await expect(page.getByRole("radio", { checked: true })).toHaveCount(0);
  await expect(page.getByRole("radio")).toHaveCount(4);
  await expectNoAxeViolations(page);

  await page.getByRole("checkbox", { name: "Transaction details" }).check();
  await page.getByRole("radio", { name: "3 months (90 days)" }).check();
  await page.getByRole("button", { name: "I agree" }).click();

  await expect(
    page.getByRole("heading", { level: 1, name: `We are sending you to ${bank}` }),
  ).toBeVisible();
  await page.getByRole("button", { name: `Continue to ${bank}` }).click();
}

// authenticate completes the customer number and the one-time password at the bank.
async function authenticate(page: Page, customer: Customer) {
  await page.getByLabel("Email address or customer number").fill(customer.customerNumber);
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByLabel("One-time password").fill(await otpOf(customer, 1));
  await page.getByRole("button", { name: "Continue" }).click();
}

// The phone and the desktop viewports of the web app (services/datarecipient/design/web-app.md, DR-0216).
const viewports = [
  { name: "phone", width: 360, height: 800 },
  { name: "desktop", width: 1280, height: 800 },
];

for (const viewport of viewports) {
  // Verifies: DR-0800, DR-0801, DR-0802, DR-0818, DR-0824, DR-0900, DR-0906, DR-0912, DR-0916, DR-0917, DR-1003, DR-1101, DR-1102, DR-1104, DR-1106, DR-1107, DR-1108, DR-1110
  test(`a member connects a bank and sees the account with its balance and its transactions (${viewport.name})`, async ({
    page,
  }) => {
    await page.setViewportSize(viewport);
    const customer = await newCustomer();
    const address = await newMemberWithDetails(page);
    await signIn(page, address, password);
    await expect(page.getByRole("heading", { level: 1, name: "Your banks" })).toBeVisible();

    await giveConsent(page);
    await authenticate(page, customer);

    await page.getByRole("checkbox", { name: new RegExp(customer.account) }).check();
    await page.getByRole("button", { name: "Share my data" }).click();

    await expect(page).toHaveURL(/\/home\?connected=/);
    await expect(page.getByText(`You connected ${bank}.`)).toBeVisible();
    const connections = page.getByRole("list", { name: "Your connected banks" });
    await expect(connections.getByRole("heading", { level: 2 })).toHaveText([bank]);

    // The first collection run starts at once after the connection, in the background, and the home page shows its
    // data when it ends (DR-1003, DR-1103).
    const accounts = page.getByRole("list", { name: `Your accounts at ${bank}` });
    await expect(accounts.getByRole("link", { name: customer.account })).toBeVisible({
      timeout: 30_000,
    });
    await expect(definitionOf(accounts, "Balance")).toHaveText("$2,495.50");
    await expect(page.getByText(/^Updated /)).toBeVisible();
    await expectNoAxeViolations(page);

    await accounts.getByRole("link", { name: customer.account }).click();
    await expect(page.getByRole("heading", { level: 1, name: customer.account })).toBeVisible();
    const transactions = page.getByRole("region", { name: "Transactions" }).getByRole("listitem");
    await expect(transactions).toHaveCount(2);
    await expect(transactions.first()).toContainText("Corner Cafe");
    await expect(transactions.first()).toContainText("-$4.50");
    await expect(transactions.nth(1)).toContainText("+$2,500.00");
    await expect(page.getByRole("button", { name: "Get new data" })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      viewport.width,
    );
    await expectNoAxeViolations(page);
  });
}

// Verifies: DR-0910, DR-0911
test("a member who cancels at the bank returns to the app with no connection", async ({ page }) => {
  const customer = await newCustomer();
  const address = await newMemberWithDetails(page);
  await signIn(page, address, password);

  await giveConsent(page);
  await authenticate(page, customer);
  await page.getByRole("button", { name: /^Cancel and go back to / }).click();

  await expect(
    page.getByRole("heading", { level: 1, name: `You cancelled at ${bank}` }),
  ).toBeVisible();
  await expect(page.getByText(/collects no data from Wattle Bank\./)).toBeVisible();
  await page.getByRole("link", { name: "Go to your banks" }).click();
  await expect(page.getByText("You have no connected bank.")).toBeVisible();
});
