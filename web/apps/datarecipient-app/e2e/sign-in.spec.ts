import { randomUUID } from "node:crypto";

import { waitForEmails } from "@cdr-lab/web-platform/e2e/mail-sink";
import { expect, test, type Page } from "@playwright/test";

const password = "a quiet orange kayak on the river";
const newPassword = "a new password for the sleepy wombat";

// Each test makes its own member, with an address that is unique to the test run (DR-0621). All data is invented.
function newAddress() {
  return `e2e-${randomUUID()}@example.test`;
}

function linkOf(text: string, path: string): string {
  const link = new RegExp(`https://\\S+${path}#token=[\\w-]+`).exec(text)?.[0];
  if (!link) throw new Error(`The email has no link to ${path}:\n${text}`);
  return link;
}

async function newMember(page: Page): Promise<string> {
  const address = newAddress();
  await page.goto("/sign-up");
  await page.getByRole("textbox", { name: "Email address" }).fill(address);
  await page.getByRole("button", { name: "Continue" }).click();
  const [email] = await waitForEmails(address);
  await page.goto(linkOf(email?.text ?? "", "/verify-email"));
  await page.getByLabel("New password", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Set password" }).click();
  await expect(page.getByText("Your email address is verified")).toBeVisible();
  return address;
}

async function signIn(page: Page, address: string, value: string) {
  await page.goto("/sign-in");
  await page.getByRole("textbox", { name: "Email address" }).fill(address);
  await page.getByLabel("Password", { exact: true }).fill(value);
  await page.getByRole("button", { name: "Sign in" }).click();
}

async function requestReset(page: Page, address: string) {
  await page.goto("/sign-in");
  await page.getByRole("link", { name: "Forgot your password?" }).click();
  await page.getByRole("textbox", { name: "Email address" }).fill(address);
  await page.getByRole("button", { name: "Send the link" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Check your email" })).toBeVisible();
}

async function setNewPassword(page: Page, link: string, value: string) {
  await page.goto(link);
  await page.getByLabel("New password", { exact: true }).fill(value);
  await page.getByRole("button", { name: "Change password" }).click();
}

const notSignedIn = "We could not sign you in. Check your email address and password.";

// Verifies: DR-0404, DR-0409, DR-0410, DR-0221
test("a member signs in, sees the home page, signs out and sees the landing page", async ({
  page,
}) => {
  const address = await newMember(page);

  await signIn(page, address, password);

  await expect(page.getByRole("heading", { level: 1, name: "Your banks" })).toBeVisible();
  await expect(page.getByText("You have no connected bank.")).toBeVisible();

  await page.getByRole("banner").getByRole("button", { name: "Sign out" }).click();

  await expect(
    page.getByRole("heading", { level: 1, name: "See all your bank accounts in one place." }),
  ).toBeVisible();
  await page.goto("/home");
  await expect(page.getByRole("heading", { level: 1, name: "Sign in" })).toBeVisible();
});

// Verifies: DR-0405, DR-0406
test("a sign-in with an unknown address and with an incorrect password give the same refusal", async ({
  page,
}) => {
  const address = await newMember(page);

  await signIn(page, newAddress(), password);
  await expect(page.getByText(notSignedIn)).toBeVisible();

  await signIn(page, address, "an incorrect password for the member");
  await expect(page.getByText(notSignedIn)).toBeVisible();
});

// Verifies: DR-0442, DR-0448, DR-0512, DR-0513, DR-0413
test("a member resets the password from the link of the email, which ends each session, and the old password does not work", async ({
  page,
  browser,
}) => {
  const address = await newMember(page);
  const other = await browser.newPage();
  await signIn(other, address, password);
  await expect(other.getByRole("heading", { level: 1, name: "Your banks" })).toBeVisible();

  await requestReset(page, address);
  const [resetEmail] = await waitForEmails(address, 2);
  expect(resetEmail?.subject).toBe("Reset your password for Sorrel");
  await setNewPassword(page, linkOf(resetEmail?.text ?? "", "/new-password"), newPassword);

  await expect(
    page.getByText("Your password changed. Sign in with your new password."),
  ).toBeVisible();
  const [changedEmail] = await waitForEmails(address, 3);
  expect(changedEmail?.subject).toBe("Your Sorrel password changed");

  await other.goto("/home");
  await expect(other.getByText("We signed you out. Sign in again.")).toBeVisible();

  await signIn(page, address, password);
  await expect(page.getByText(notSignedIn)).toBeVisible();

  await signIn(page, address, newPassword);
  await expect(page.getByRole("heading", { level: 1, name: "Your banks" })).toBeVisible();
  await other.close();
});

// Verifies: DR-0445, DR-0449
test("a second reset request makes the first link stop working, and a used link does not work again", async ({
  page,
}) => {
  const address = await newMember(page);
  await requestReset(page, address);
  await requestReset(page, address);
  const emails = await waitForEmails(address, 3);
  const [newest, oldest] = emails.map((email) => email.text);

  await setNewPassword(page, linkOf(oldest ?? "", "/new-password"), newPassword);
  await expect(
    page.getByRole("heading", { level: 1, name: "This link does not work" }),
  ).toBeVisible();

  const link = linkOf(newest ?? "", "/new-password");
  await setNewPassword(page, link, newPassword);
  await expect(page.getByText("Your password changed.")).toBeVisible();

  await setNewPassword(page, link, `${newPassword} again`);
  await expect(
    page.getByRole("heading", { level: 1, name: "This link does not work" }),
  ).toBeVisible();
});

const signIns = 20;

// The browser sends the sign-ins, so that the request has the origin of the web app.
// Verifies: DR-0015
test(`95 % of ${signIns} sign-ins complete within 500 ms`, async ({ page }) => {
  const address = await newMember(page);

  const durations = await page.evaluate(
    async ({ email, value, count }) => {
      const result: number[] = [];
      for (let i = 0; i < count; i++) {
        const start = performance.now();
        // oxlint-disable-next-line no-await-in-loop -- one sign-in at a time, so that each time is the time of one.
        const response = await fetch("/api/session", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ email, password: value }),
        });
        result.push(performance.now() - start);
        if (response.status !== 204) throw new Error(`sign-in ${i + 1} gave ${response.status}`);
      }
      return result;
    },
    { email: address, value: password, count: signIns },
  );

  const sorted = durations.toSorted((a, b) => a - b);
  const p95 = sorted[Math.ceil(0.95 * sorted.length) - 1] ?? Infinity;
  expect(p95, `the durations in ms: ${sorted.map(Math.round).join(", ")}`).toBeLessThanOrEqual(500);
});
