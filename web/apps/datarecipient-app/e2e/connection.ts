import { randomUUID } from "node:crypto";

import { expectNoAxeViolations } from "@cdr-lab/web-platform/e2e/checks";
import {
  createAccount,
  createCustomer,
  createTransaction,
  type Customer,
  requiredEnv,
  uniqueAccountNumber,
} from "@cdr-lab/web-platform/e2e/dataholder-lab";
import { waitForEmails } from "@cdr-lab/web-platform/e2e/mail-sink";
import { expect, type Page } from "@playwright/test";

export const bank = "Wattle Bank";

const hourAgo = (hours: number) => new Date(Date.now() - hours * 60 * 60 * 1000).toISOString();

// The banks of the lab have no seed customers, so each test makes its own customer at the bank (wattle-bank by
// default), with one open account with two transactions, and its own member. All data is invented. The test runs also
// in CI, where the lab has no conformance data.
export async function newCustomer(operatorURL?: string): Promise<Customer & { account: string }> {
  const customer = await createCustomer(
    {
      firstName: "Alex",
      lastName: "Citizen",
      emailAddress: `e2e-${randomUUID()}@example.test`,
    },
    operatorURL,
  );
  const account = `Everyday ${randomUUID().slice(0, 8)}`;
  const accountId = await createAccount(
    customer.customerNumber,
    {
      displayName: account,
      productCategory: "TRANS_AND_SAVINGS_ACCOUNTS",
      productName: "Everyday Account",
      bsb: "372100",
      accountNumber: uniqueAccountNumber(),
    },
    operatorURL,
  );
  // The times are some hours ago, so that they are in the default period of the bank also with a small clock skew.
  await createTransaction(
    customer.customerNumber,
    accountId,
    {
      type: "TRANSFER_INCOMING",
      status: "POSTED",
      description: "Salary",
      amount: "2500.00",
      reference: "Pay",
      postingDateTime: hourAgo(3),
    },
    operatorURL,
  );
  await createTransaction(
    customer.customerNumber,
    accountId,
    {
      type: "PAYMENT",
      status: "POSTED",
      description: "Corner Cafe",
      amount: "-4.50",
      reference: "Card",
      postingDateTime: hourAgo(2),
    },
    operatorURL,
  );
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
export async function giveConsent(page: Page, name = bank) {
  await page.getByRole("main").getByRole("link", { name: "Connect a bank" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Connect a bank" })).toBeVisible();

  const item = page.getByRole("main").getByRole("link", { name });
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

  await expect(page.getByRole("heading", { level: 1, name: `Connect ${name}` })).toBeVisible();
  await expect(page.getByRole("checkbox", { name: "Transaction details" })).not.toBeChecked();
  await expect(page.getByRole("radio", { checked: true })).toHaveCount(0);
  await expect(page.getByRole("radio")).toHaveCount(4);
  await expectNoAxeViolations(page);

  await page.getByRole("checkbox", { name: "Transaction details" }).check();
  await page.getByRole("radio", { name: "3 months (90 days)" }).check();
  await page.getByRole("button", { name: "I agree" }).click();

  await expect(
    page.getByRole("heading", { level: 1, name: `We are sending you to ${name}` }),
  ).toBeVisible();
  await page.getByRole("button", { name: `Continue to ${name}` }).click();
}

// authenticate completes the customer number and the one-time password at the bank.
export async function authenticate(page: Page, customer: Customer) {
  await page.getByLabel("Email address or customer number").fill(customer.customerNumber);
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByLabel("One-time password").fill(await otpOf(customer, 1));
  await page.getByRole("button", { name: "Continue" }).click();
}

// connect gives the consent at the bank, authenticates and shares the account, and waits for the home page.
export async function connect(page: Page, name: string, customer: Customer & { account: string }) {
  await giveConsent(page, name);
  await authenticate(page, customer);
  await page.getByRole("checkbox", { name: new RegExp(customer.account) }).check();
  await page.getByRole("button", { name: "Share my data" }).click();
  await expect(page.getByText(`You connected ${name}.`)).toBeVisible();
}

// The online bank site accepts any password.
export async function openBankDataSharing(page: Page, customer: Customer): Promise<Page> {
  const bankSite = await page.context().newPage();
  await bankSite.goto(new URL("/sign-in", requiredEnv("BANK_SITE_URL")).href);
  await bankSite.getByLabel("Email address or customer number").fill(customer.customerNumber);
  await bankSite.getByLabel("Password").fill("any password at all");
  await bankSite.getByRole("button", { name: "Sign in" }).click();
  await bankSite
    .getByRole("navigation", { name: "Main" })
    .getByRole("link", { name: "Data sharing" })
    .click();
  return bankSite;
}
