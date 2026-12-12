import { randomUUID } from "node:crypto";

import { waitForEmails } from "@cdr-lab/web-platform/e2e/mail-sink";
import { expect, test, type Page } from "@playwright/test";

const password = "a quiet orange kayak on the river";

// Each test creates its own member, with an address that is unique to the test run (DR-0621). All data is invented.
function newAddress() {
  return `e2e-${randomUUID()}@example.test`;
}

async function signUp(page: Page, address: string) {
  await page.goto("/sign-up");
  await page.getByRole("textbox", { name: "Email address" }).fill(address);
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Check your email" })).toBeVisible();
}

function verificationLink(text: string): string {
  const link = /https:\/\/\S+\/verify-email#token=[\w-]+/.exec(text)?.[0];
  if (!link) throw new Error(`The email has no verification link:\n${text}`);
  return link;
}

async function setPassword(page: Page, link: string, value: string) {
  await page.goto(link);
  await page.getByLabel("New password").fill(value);
  await page.getByRole("button", { name: "Set password" }).click();
}

// Verifies: DR-0308, DR-0336, DR-0510, DR-0620
test("a consumer signs up, opens the link of the email, sets a password and sees that the address is verified", async ({
  page,
}) => {
  const address = newAddress();
  await page.goto("/");
  await page.getByRole("main").getByRole("link", { name: "Sign up" }).click();
  await signUp(page, address);

  const [email] = await waitForEmails(address);
  expect(email?.subject).toBe("Confirm your email address for Sorrel");
  const link = verificationLink(email?.text ?? "");
  expect(link.startsWith("https://localhost:8585/verify-email#token=")).toBe(true);

  await setPassword(page, link, password);

  await expect(
    page.getByText("Your email address is verified, and your membership is ready."),
  ).toBeVisible();
  expect(new URL(page.url()).pathname).toBe("/sign-in");
});

// Verifies: DR-0307, DR-0309, DR-0511
test("a sign-up with the address of a member shows the same page and sends the email for an address with a member", async ({
  page,
}) => {
  const address = newAddress();
  await signUp(page, address);
  const [email] = await waitForEmails(address);
  await setPassword(page, verificationLink(email?.text ?? ""), password);
  await expect(page.getByText("Your email address is verified")).toBeVisible();

  await signUp(page, address.toUpperCase());

  const [latest] = await waitForEmails(address, 2);
  expect(latest?.subject).toBe("Someone tried to sign up for Sorrel with your email address");
  expect(latest?.text).toContain("https://localhost:8585/sign-in");
});

// Verifies: DR-0311, DR-0335, DR-0337
test("of two links for one address, the link that the consumer submits makes the member and the other stops working", async ({
  page,
}) => {
  const address = newAddress();
  await signUp(page, address);
  await signUp(page, address);
  const emails = await waitForEmails(address, 2);
  const [newest, oldest] = emails.map((email) => verificationLink(email.text));

  await setPassword(page, oldest ?? "", password);
  await expect(page.getByText("Your email address is verified")).toBeVisible();

  await setPassword(page, newest ?? "", "a different password for the other link");
  await expect(
    page.getByRole("heading", { level: 1, name: "This link does not work" }),
  ).toBeVisible();
});

// Verifies: DR-0315, DR-0317
for (const { value, reason } of [
  {
    value: "123456789987654321",
    reason: "This password is too common. Choose a different password",
  },
  { value: "Sorrel", reason: "Enter a password with at least 15 characters" },
  {
    value: "aaaaaaaaaaaaaaaa",
    reason: "This password repeats one character. Choose a different password",
  },
]) {
  test(`the page of the link refuses the password ${value} and says why`, async ({ page }) => {
    const address = newAddress();
    await signUp(page, address);
    const [email] = await waitForEmails(address);

    await setPassword(page, verificationLink(email?.text ?? ""), value);

    await expect(page.getByLabel("New password")).toHaveAttribute("aria-invalid", "true");
    await expect(page.getByRole("link", { name: reason })).toBeVisible();
  });
}
