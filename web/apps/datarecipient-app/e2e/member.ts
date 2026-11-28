import { randomUUID } from "node:crypto";

import { waitForEmails } from "@cdr-lab/web-platform/e2e/mail-sink";
import { expect, type Page } from "@playwright/test";

export const password = "a quiet orange kayak on the river";

// Invented member details, as the member details page sends them.
export const details = {
  givenNames: "Alex",
  familyName: "Citizen",
  oneName: false,
  dateOfBirth: "1990-03-15",
  mobileNumber: "0412 345 678",
  unit: "",
  streetNumber: "12",
  streetName: "Example Street",
  suburb: "Sampletown",
  state: "NSW",
  postcode: "2000",
};

// Each test makes its own member, with an address that is unique to the test run (DR-0621). All data is invented.
export function newAddress() {
  return `e2e-${randomUUID()}@example.test`;
}

export function linkOf(text: string, path: string): string {
  const link = new RegExp(`https://\\S+${path}#token=[\\w-]+`).exec(text)?.[0];
  if (!link) throw new Error(`The email has no link to ${path}:\n${text}`);
  return link;
}

// newMember makes a member with no member details, and gives the email address.
export async function newMember(page: Page): Promise<string> {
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

// send sends a request of the web app from the page, so that the request has the origin of the web app.
function send(page: Page, method: string, path: string, body?: unknown): Promise<number> {
  return page.evaluate(
    async ([m, p, b]) => {
      const response = await fetch(p, {
        method: m,
        headers: { "Content-Type": "application/json" },
        body: b === undefined ? null : JSON.stringify(b),
      });
      return response.status;
    },
    [method, path, body] as const,
  );
}

// newMemberWithDetails also saves the member details with the API of the web app, and signs out.
export async function newMemberWithDetails(page: Page): Promise<string> {
  const address = await newMember(page);
  expect(await send(page, "POST", "/api/session", { email: address, password })).toBe(204);
  expect(await send(page, "PUT", "/api/member-details", details)).toBe(204);
  expect(await send(page, "DELETE", "/api/session")).toBe(204);
  return address;
}

export async function signIn(page: Page, address: string, value: string) {
  await page.goto("/sign-in");
  await page.getByRole("textbox", { name: "Email address" }).fill(address);
  await page.getByLabel("Password", { exact: true }).fill(value);
  await page.getByRole("button", { name: "Sign in" }).click();
}
