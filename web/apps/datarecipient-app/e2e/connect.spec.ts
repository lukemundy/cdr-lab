import { readFileSync } from "node:fs";

import { definitionOf, expectNoAxeViolations } from "@cdr-lab/web-platform/e2e/checks";
import { type Customer, runs } from "@cdr-lab/web-platform/e2e/dataholder-lab";
import { expect, type Page, test } from "@playwright/test";

import type { ConsentRecord, RecordsCopy } from "../src/api/client";

import {
  authenticate,
  bank,
  connect,
  giveConsent,
  newCustomer,
  openBankDataSharing,
} from "./connection";
import { newMemberWithDetails, password, signIn } from "./member";

// The second bank of the data recipient CI job (services/datarecipient/design/deployment.md, DR-0623). The lab runs it
// with mise run up --all-banks.
const secondBank = { name: "Redgum Bank", operatorURL: "http://localhost:8280" };

// The wait for the copy of the logo can take one refresh of the Register.
test.describe.configure({ timeout: 120_000 });

// Verifies: DR-0800, DR-0801, DR-0802, DR-0818, DR-0824, DR-0900, DR-0906, DR-0912, DR-0916, DR-0917, DR-1003, DR-1101, DR-1102, DR-1104, DR-1106, DR-1107, DR-1108, DR-1110, DR-1160, DR-1163, DR-1173
test("a member connects a bank and sees the account with its balance and its transactions", async ({
  page,
}) => {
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
  // The project of Playwright gives the phone or the desktop viewport (DR-0216).
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
    page.viewportSize()?.width ?? 0,
  );
  await expectNoAxeViolations(page);

  // The consumer dashboard shows the consent with the first collection run (DR-1160, DR-1163, DR-1173).
  await page
    .getByRole("navigation", { name: "Main" })
    .getByRole("link", { name: "Data sharing" })
    .click();
  await expect(page.getByRole("heading", { level: 1, name: "Data sharing" })).toBeVisible();
  const consent = page
    .getByRole("region", { name: "Current consents" })
    .getByRole("article", { name: bank });
  await expect(consent.getByText("Active", { exact: true })).toBeVisible();
  await expect(definitionOf(consent, "Sharing period")).toHaveText("3 months (90 days)");
  const accountCluster = consent.getByRole("region", { name: "Account name, type and balance" });
  await expect(definitionOf(accountCluster, "Successful collections")).toHaveText("1");
  await expect(consent.getByRole("region", { name: "Transaction details" })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
    page.viewportSize()?.width ?? 0,
  );
  await expectNoAxeViolations(page);
});

// Verifies: DR-0910, DR-0911, DR-1167, DR-1174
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

  // The consent with no authorisation is an ended consent on the dashboard (DR-1167, DR-1187).
  await page.goto("/data-sharing");
  const consent = page
    .getByRole("region", { name: "Ended consents" })
    .getByRole("article", { name: bank });
  await expect(consent.getByText("Not connected", { exact: true })).toBeVisible();
  // The consent has the two data clusters, and each one says that no run got it (DR-1174).
  const clusters = ["Account name, type and balance", "Transaction details"];
  await Promise.all(
    clusters.map((cluster) =>
      expect(
        consent.getByRole("region", { name: cluster }).getByText("No data collected"),
      ).toBeVisible(),
    ),
  );
  await expectNoAxeViolations(page);
});

// Verifies: DR-0623, DR-0839
test("a member connects two banks and sees the accounts of both", async ({ page }) => {
  test.skip(
    !(await runs(`${secondBank.operatorURL}/livez`)),
    `${secondBank.name} does not run in this lab`,
  );
  const first = await newCustomer();
  const second = await newCustomer(secondBank.operatorURL);
  const address = await newMemberWithDetails(page);
  await signIn(page, address, password);

  await connect(page, bank, first);

  // The bank selection page labels the connected bank, and no other bank.
  await page.getByRole("main").getByRole("link", { name: "Connect a bank" }).click();
  const banks = page.getByRole("main").getByRole("list");
  await expect(banks.getByRole("link", { name: `${bank} Connected` })).toBeVisible();
  await expect(banks.getByText("Connected", { exact: true })).toHaveCount(1);
  await page.goto("/home");

  await connect(page, secondBank.name, second);

  // The newest connection is first, and each connection shows its account.
  const connections = page.getByRole("list", { name: "Your connected banks" });
  await expect(connections.getByRole("heading", { level: 2 })).toHaveText([secondBank.name, bank]);
  const accountOf = (name: string, customer: { account: string }) =>
    page
      .getByRole("list", { name: `Your accounts at ${name}` })
      .getByRole("link", { name: customer.account });
  await expect(accountOf(secondBank.name, second)).toBeVisible({ timeout: 30_000 });
  await expect(accountOf(bank, first)).toBeVisible({ timeout: 30_000 });
});

// Verifies: DR-1210, DR-1179, DR-1180, DR-1182, DR-1183
test("a member stops the sharing on the dashboard, and the bank ends the arrangement", async ({
  page,
}) => {
  const customer = await newCustomer();
  const address = await newMemberWithDetails(page);
  await signIn(page, address, password);
  await connect(page, bank, customer);

  await page
    .getByRole("navigation", { name: "Main" })
    .getByRole("link", { name: "Data sharing" })
    .click();
  const current = page
    .getByRole("region", { name: "Current consents" })
    .getByRole("article", { name: bank });
  await current.getByRole("button", { name: "Stop sharing" }).click();

  const dialog = page.getByRole("alertdialog", {
    name: `Stop sharing your data from ${bank}?`,
  });
  await expect(dialog).toContainText("We tell the bank to stop the sharing.");
  await expect(dialog).toContainText("You cannot reverse this action.");
  await expectNoAxeViolations(page);
  await dialog.getByRole("button", { name: "Stop sharing" }).click();

  await expect(dialog).toBeHidden();
  await expect(page.getByText(`You stopped sharing your data from ${bank}.`)).toBeVisible();
  const withdrawn = page
    .getByRole("region", { name: "Ended consents" })
    .getByRole("article", { name: bank });
  // The status badge is beside the name of the bank, and the end time has the term "Withdrawn" too.
  await expect(
    withdrawn.locator(".connection-bank").getByText("Withdrawn", { exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("region", { name: "Current consents" })).toHaveCount(0);
  await expectNoAxeViolations(page);

  await page.goto("/home");
  await expect(page.getByText("You have no connected bank.")).toBeVisible();

  // The data recipient revokes the arrangement at the bank in the request of the withdrawal (DR-1198), so the online
  // bank site shows it in the ended consents of the customer.
  const bankSite = await openBankDataSharing(page, customer);
  await expect(
    bankSite.getByRole("region", { name: "Ended consents" }).getByRole("article"),
  ).toHaveCount(1);
  await expect(bankSite.getByRole("region", { name: "Current consents" })).toHaveCount(0);
});

// Verifies: DR-1260, DR-1254, DR-1256, DR-1258, DR-1340
test("a member sees that the bank ended the sharing, deletes the data, and gets the copy of the records", async ({
  page,
}) => {
  const customer = await newCustomer();
  const address = await newMemberWithDetails(page);
  await signIn(page, address, password);
  await connect(page, bank, customer);
  const accounts = page.getByRole("list", { name: `Your accounts at ${bank}` });
  await expect(accounts.getByRole("link", { name: customer.account })).toBeVisible({
    timeout: 30_000,
  });

  // The bank sends its notice to the data recipient in the request of the withdrawal (DH-0924).
  const bankSite = await openBankDataSharing(page, customer);
  await bankSite
    .getByRole("region", { name: "Current consents" })
    .getByRole("article")
    .getByRole("button", { name: "Stop sharing" })
    .click();
  await bankSite.getByRole("alertdialog").getByRole("button", { name: "Stop sharing" }).click();
  await expect(bankSite.getByRole("region", { name: "Ended consents" })).toBeVisible();
  await bankSite.close();

  await page.goto("/data-sharing");
  const current = page
    .getByRole("region", { name: "Current consents" })
    .getByRole("article", { name: bank });
  const badge = current.locator(".connection-bank").getByText("Ended by the bank", { exact: true });
  // A short poll with a load of the page, because the dashboard shows the state at the time of the request.
  await expect(async () => {
    await page.reload();
    await expect(badge).toBeVisible({ timeout: 1_000 });
  }).toPass({ timeout: 15_000 });
  await expect(current).toContainText(`${bank} stopped the sharing.`);
  await expectNoAxeViolations(page);

  await page.goto("/home");
  await expect(page.getByText(`${bank} stopped the sharing with`)).toBeVisible();
  await expect(accounts.getByRole("link", { name: customer.account })).toBeVisible();
  await page.getByRole("link", { name: "Go to data sharing" }).click();

  await current.getByRole("button", { name: "Delete data" }).click();
  const dialog = page.getByRole("alertdialog", { name: `Delete your data from ${bank}?` });
  await expect(dialog).not.toContainText("We tell the bank to stop the sharing.");
  await dialog.getByRole("button", { name: "Delete data" }).click();

  await expect(dialog).toBeHidden();
  await expect(page.getByText(`You deleted your data from ${bank}.`)).toBeVisible();
  const withdrawn = page
    .getByRole("region", { name: "Ended consents" })
    .getByRole("article", { name: bank });
  await expect(
    withdrawn.locator(".connection-bank").getByText("Withdrawn", { exact: true }),
  ).toBeVisible();
  await expect(definitionOf(withdrawn, "Ended by the bank")).not.toBeEmpty();
  await expect(definitionOf(withdrawn, "Data deleted")).not.toContainText("within 1 hour");

  await expectCopyOfTheRecords(page, customer);

  await page.goto("/home");
  await expect(page.getByText("You have no connected bank.")).toBeVisible();
});

// The data recipient sends the emails at its own times, so the check of the sequence leaves out the notifications.
const expectedKinds = [
  "consent_given",
  "authorisation_granted",
  "collection_succeeded",
  "notice_from_bank",
  "consent_withdrawn",
  "data_deleted",
];

const recordNames: Record<ConsentRecord["kind"], string> = {
  consent_given: "You gave the consent",
  authorisation_granted: "The bank gave the authorisation",
  collection_succeeded: "We collected your data",
  notice_from_bank: "The bank ended the sharing",
  consent_withdrawn: "You withdrew the consent",
  data_deleted: "We deleted your collected data",
  notification_sent: "We sent you an email",
  authorisation_not_granted: "The connection ended with no authorisation",
  collection_failed: "A collection of your data failed",
  consent_expired: "The consent expired",
};

async function expectCopyOfTheRecords(page: Page, customer: Customer & { account: string }) {
  const records = page.getByRole("region", { name: "Your records" });
  const download = page.waitForEvent("download");
  await records.getByRole("link", { name: "Download records" }).click();
  const saved = await download;
  expect(saved.suggestedFilename()).toMatch(/^sorrel-records-\d{4}-\d{2}-\d{2}\.json$/);
  const text = readFileSync(await saved.path(), "utf8");
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the OpenAPI document gives the shape, and the checks below fail when the copy does not have it.
  const copy = JSON.parse(text) as RecordsCopy;

  // The member has one consent.
  expect(copy.consents).toHaveLength(1);
  const [consent] = copy.consents;
  if (!consent) throw new Error("The copy has no consent.");
  expect(consent.bankName).toBe(bank);
  expect(consent.status).toBe("withdrawn");
  const kinds = consent.records.map((r) => r.kind);
  expect(kinds.filter((kind) => kind !== "notification_sent")).toEqual(expectedKinds);
  for (const record of consent.records) {
    expect(Date.parse(record.recordedAt), `${record.kind} recordedAt`).not.toBeNaN();
    expect(Date.parse(record.occurredAt), `${record.kind} occurredAt`).not.toBeNaN();
    expect(Date.parse(record.occurredAt)).toBeLessThanOrEqual(Date.parse(record.recordedAt));
  }
  const of = (kind: string) => consent.records.find((r) => r.kind === kind);
  expect(of("collection_succeeded")).toMatchObject({
    trigger: "first",
    accounts: 1,
    transactions: 2,
  });
  expect(of("consent_withdrawn")).toMatchObject({ method: "dashboard", ended: ["use"] });
  expect(copy.recordsWithNoContent.map((r) => [r.paragraphs, r.content])).toEqual([
    [["d", "da"], "None"],
    [["f"], "None"],
    [["m"], "None"],
  ]);
  // The copy has no collected data (DR-1337), also after the deletion (DR-1338).
  for (const value of [
    customer.account,
    customer.customerNumber,
    "Salary",
    "Corner Cafe",
    "2500.00",
    "-4.50",
  ]) {
    expect(text).not.toContain(value);
  }

  await records.getByRole("link", { name: "Print records" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Your records" })).toBeVisible();
  const printed = page.getByRole("region", { name: bank }).locator(".record");
  await expect(printed.locator(".record-name")).toHaveText(
    consent.records.map((r) => recordNames[r.kind]),
  );
  const dates = consent.records.map(() => /^\d+ \w+ 20\d\d, /);
  await expect(definitionOf(printed, "Time of the event")).toHaveText(dates);
  await expect(definitionOf(printed, "Recorded")).toHaveText(dates);
  const none = page.getByRole("region", { name: "Records that we do not keep" });
  await expect(none.getByRole("listitem")).toHaveCount(3);
  await expectNoAxeViolations(page);

  // On paper, the page has no header, no footer and no action (DR-1312).
  await page.emulateMedia({ media: "print" });
  await expect(page.locator(".app-header")).toBeHidden();
  await expect(page.getByRole("contentinfo")).toBeHidden();
  await expect(page.getByRole("button", { name: "Print" })).toBeHidden();
  await expect(printed.first()).toBeVisible();
  await page.emulateMedia({ media: null });
}
