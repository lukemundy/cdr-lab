import { expectNoAxeViolations } from "@cdr-lab/ui/test/checks";
import { afterEach, describe, expect, onTestFinished, test, vi } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { Bank, ConsentRequest, Connection } from "./api/client";
import { replacementConsequences } from "./consent/v4";
import { browser } from "./navigation";
import {
  http,
  narrowWidth,
  presets,
  renderApp,
  serveSession,
  showPreset,
  worker,
} from "./test/app";
import { withdrawalConsequences } from "./withdrawal";

const logoPath =
  "data:image/svg+xml," +
  encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"/>');

const wattle: Bank = { bankBrandId: "wattle", brandName: "Wattle Bank", logoPath };

const problem = (status: number, detail: string) => ({
  type: "about:blank" as const,
  title: "Error",
  status,
  detail,
});

function serveBanks() {
  worker.use(
    http.get("/api/banks", ({ response }) =>
      response(200).json({ banks: [wattle], accreditationNumber: "ADR-FRN-0001" }),
    ),
  );
}

function recordConsent() {
  const sent: ConsentRequest[] = [];
  worker.use(
    http.post("/api/consents", async ({ request, response }) => {
      const body = await request.json();
      sent.push(body);
      if (body.sharingPeriodDays === 0) {
        return response(400).json({
          type: "https://github.com/lukemundy/cdr-lab/blob/main/pkg/platform/problem/DESIGN.md#prob-0002",
          title: "Values in the request are not valid",
          status: 400,
          detail: "Check the values that have an error.",
          errors: [
            {
              pointer: "#/sharingPeriodDays",
              detail: "Select how long you want to share your data",
            },
          ],
        });
      }
      return response(201).json({ consentId: "consent-1" });
    }),
  );
  return sent;
}

function serveConnections(connections: Connection[]) {
  worker.use(http.get("/api/connections", ({ response }) => response(200).json({ connections })));
}

const main = () => page.getByRole("main");

afterEach(() => {
  vi.restoreAllMocks();
});

// Verifies: DR-0802
test("each bank of the bank selection page opens its consent page", async () => {
  serveSession();
  serveBanks();

  renderApp("/connect");

  await main().getByRole("link", { name: "Wattle Bank" }).click();
  await expect
    .element(page.getByRole("heading", { level: 1, name: "Connect Wattle Bank" }))
    .toBeVisible();
});

// Verifies: DR-0804, DR-0805, DR-0806, DR-0807, DR-0808, DR-0809, DR-0810, DR-0811, DR-0812, DR-0813, DR-0814, DR-0815, DR-0816, DR-0818
test("the consent page gives each item of rule 4.11(3), and selects no sharing period and no optional data", async () => {
  serveSession();
  serveBanks();

  renderApp("/connect/wattle");

  await expect
    .element(page.getByRole("heading", { level: 1, name: "Connect Wattle Bank" }))
    .toBeVisible();
  expect(main().element().querySelector("img.bank-logo")?.getAttribute("src")).toBe(
    wattle.logoPath,
  );

  const text = main().element().textContent ?? "";
  for (const required of [
    "Fernleaf asks to collect your data from Wattle Bank. Fernleaf is an accredited data recipient under the Consumer Data Right. Its accreditation number is ADR-FRN-0001.",
    "Account name, type and balance",
    "Name of account",
    "Type of account",
    "Account balance",
    "We need your account names, types and balances to show your accounts.",
    "Incoming and outgoing transactions; Amounts; Dates; Descriptions of transactions; Who you have sent money to and received money from.",
    "We need your transactions to show them in each account. You can connect without them.",
    "We use your data only to show your accounts, balances and transactions to you in Fernleaf. We do not use it for any other purpose.",
    "We collect it once a day, and whenever you ask for new data.",
    "The first time, we collect your transactions from up to 90 days before you connect.",
    "You can withdraw your consent at any time. Select Stop sharing on the Data sharing page, or email cdr@fernleaf.test. Fernleaf then stops collecting your data from Wattle Bank.",
    "We delete your data when your consent ends, or when we no longer need it. We do not de-identify your data.",
  ]) {
    expect(text).toContain(required);
  }

  await expect
    .element(main().getByRole("checkbox", { name: "Transaction details" }))
    .not.toBeChecked();
  expect(main().getByRole("checkbox").elements()).toHaveLength(1);
  const radios = main().getByRole("radio").elements();
  expect(radios.map((r) => r.closest("label")?.textContent)).toEqual([
    "1 month (30 days)",
    "3 months (90 days)",
    "6 months (180 days)",
    "12 months (365 days)",
  ]);
  expect(radios.filter((r) => r instanceof HTMLInputElement && r.checked)).toEqual([]);
  expect(
    main()
      .getByRole("button")
      .elements()
      .map((b) => b.textContent),
  ).toEqual(["I agree"]);
  await expect
    .element(main().getByRole("link", { name: "Cancel" }))
    .toHaveAttribute("href", "/home");
});

// Verifies: DR-0819
test("a sharing period shows the date on which the consent expires", async () => {
  serveSession();
  serveBanks();
  // Only Date is fake. The actions and expect.element move it by a few milliseconds, which do not change the date.
  vi.useFakeTimers({ toFake: ["Date"], now: new Date("2026-11-29T08:00:00Z") });
  onTestFinished(() => {
    vi.useRealTimers();
  });

  renderApp("/connect/wattle");
  await main().getByText("12 months (365 days)").click();

  await expect.element(main().getByText("Your consent expires on 29 November 2027.")).toBeVisible();
});

// Verifies: DR-0820, DR-0823, DR-0824
test("I agree records the consent with the choices of the member and shows the redirection notice", async () => {
  serveSession();
  serveBanks();
  const sent = recordConsent();

  renderApp("/connect/wattle");
  await main().getByText("Transaction details").click();
  await main().getByText("3 months (90 days)").click();
  await main().getByRole("button", { name: "I agree" }).click();

  await expect
    .element(page.getByRole("heading", { level: 1, name: "We're sending you to Wattle Bank" }))
    .toBeVisible();
  expect(sent).toEqual([
    { bankBrandId: "wattle", transactions: true, sharingPeriodDays: 90, consentVersion: 4 },
  ]);
});

// Verifies: DR-0919, DR-0921
test("the consent from the offer to connect again has the consent that it replaces", async () => {
  serveSession();
  serveBanks();
  const sent = recordConsent();

  renderApp("/connect/wattle?replaces=consent-0");
  await main().getByText("1 month (30 days)").click();
  await main().getByRole("button", { name: "I agree" }).click();

  await expect
    .element(page.getByRole("heading", { level: 1, name: "We're sending you to Wattle Bank" }))
    .toBeVisible();
  expect(sent).toEqual([
    {
      bankBrandId: "wattle",
      transactions: false,
      sharingPeriodDays: 30,
      consentVersion: 4,
      replacesConsentId: "consent-0",
    },
  ]);
});

// Verifies: DR-1204
test("the consent page from the offer to connect again says that it withdraws the consent that needs attention", async () => {
  serveSession();
  serveBanks();

  renderApp("/connect/wattle?replaces=consent-0");

  const replacement = main().getByRole("region", { name: "A connection needs attention" });
  await expect.element(replacement).toBeVisible();
  const text = replacement.element().textContent ?? "";
  for (const required of [
    "When your new connection to Wattle Bank is complete, Fernleaf withdraws your consent for the connection to Wattle Bank that needs attention. You cannot undo this.",
    "We delete the accounts, balances and transactions that we collected from the bank within 1 hour.",
    "We tell the bank to stop sharing your data.",
  ]) {
    expect(text).toContain(required);
  }
  expect(replacement.getByRole("listitem").elements()).toHaveLength(2);
  expect(withdrawalConsequences).toEqual(expect.arrayContaining(replacementConsequences));
  const agree = main().getByRole("button", { name: "I agree" }).element();
  expect(
    replacement.element().compareDocumentPosition(agree) & Node.DOCUMENT_POSITION_FOLLOWING,
  ).toBeTruthy();
});

// Verifies: DR-1204
test("the consent page of a first connection does not say that it withdraws a consent", async () => {
  serveSession();
  serveBanks();

  renderApp("/connect/wattle");

  await expect
    .element(page.getByRole("heading", { level: 1, name: "Connect Wattle Bank" }))
    .toBeVisible();
  expect(main().getByRole("region", { name: "A connection needs attention" }).elements()).toEqual(
    [],
  );
});

// Verifies: DR-0822
test("I agree with no sharing period shows the field error at the sharing period", async () => {
  serveSession();
  serveBanks();
  const sent = recordConsent();

  renderApp("/connect/wattle");
  await main().getByRole("button", { name: "I agree" }).click();

  await expect
    .element(page.getByRole("group", { name: "Sharing period" }))
    .toHaveAccessibleDescription("Select how long you want to share your data");
  expect(sent).toEqual([
    { bankBrandId: "wattle", transactions: false, sharingPeriodDays: 0, consentVersion: 4 },
  ]);
});

// Verifies: DR-0825, DR-0826, DR-0900
test("the redirection notice names the bank and the one-time password, and continues to the bank", async () => {
  serveSession();
  serveBanks();
  const opened: string[] = [];
  vi.spyOn(browser, "open").mockImplementation((url) => opened.push(url));
  worker.use(
    http.post("/api/consents/{consentId}/authorisation", ({ params, response }) =>
      response(200).json({
        authorisationUrl: `https://bank.example/authorize?consent=${params.consentId}`,
      }),
    ),
  );

  renderApp("/connect/wattle/notice/consent-1");

  await expect
    .element(page.getByRole("heading", { level: 1, name: "We're sending you to Wattle Bank" }))
    .toBeVisible();
  expect(main().element().textContent).toContain(
    "At Wattle Bank, you confirm your identity with a one-time password that Wattle Bank sends you. Wattle Bank doesn't ask for your password.",
  );
  await expect
    .element(main().getByRole("link", { name: "Cancel" }))
    .toHaveAttribute("href", "/home");
  await main().getByRole("button", { name: "Continue to Wattle Bank" }).click();

  await expect.poll(() => opened).toEqual(["https://bank.example/authorize?consent=consent-1"]);
});

// Verifies: DR-0729, DR-0905
test("a bank that cannot be connected now gives a page that says so", async () => {
  serveSession();
  serveBanks();
  worker.use(
    http.post("/api/consents/{consentId}/authorisation", ({ response }) =>
      response(503).json(problem(503, "We can't connect this bank now. Try again later.")),
    ),
  );

  renderApp("/connect/wattle/notice/consent-1");
  await main().getByRole("button", { name: "Continue to Wattle Bank" }).click();

  await expect.element(main().getByText("We can't connect Wattle Bank right now")).toBeVisible();
});

function serveCallback(status: number, body: object) {
  const sent: string[] = [];
  worker.use(
    http.post("/api/authorisation-responses", async ({ request }) => {
      sent.push((await request.json()).response);
      return Response.json(body, { status });
    }),
  );
  return sent;
}

// Verifies: DR-0906, DR-0917
const runStatus = {
  expiresAt: "2027-02-27T08:00:00Z",
  collecting: true,
  needsAttention: false,
  endedByBank: false,
  lastRunFailed: false,
  transactionsShared: true,
  accounts: [],
};

test("the callback posts the response, removes it from the address, and shows the new connection", async () => {
  serveSession();
  serveBanks();
  serveConnections([
    {
      consentId: "consent-1",
      bankBrandId: "wattle",
      brandName: "Wattle Bank",
      logoPath,
      connectedAt: "2026-11-29T08:00:00Z",
      ...runStatus,
    },
  ]);
  const sent = serveCallback(200, { outcome: "connected", bankBrandId: "wattle" });

  const router = renderApp("/connect/callback?response=header.claims.signature");

  await expect
    .element(page.getByText("You connected Wattle Bank. Fernleaf is getting your data."))
    .toBeVisible();
  expect(sent).toEqual(["header.claims.signature"]);
  expect(router.state.location.pathname).toBe("/home");
});

// Verifies: DR-0908, DR-0909, DR-0910, DR-0911, DR-0915
test.each([
  {
    name: "cancelled",
    status: 200,
    body: { outcome: "cancelled", bankBrandId: "wattle" },
    heading: "You cancelled at Wattle Bank",
  },
  {
    name: "not authorised",
    status: 200,
    body: { outcome: "notAuthorised", bankBrandId: "wattle" },
    heading: "Wattle Bank didn't authorise the sharing",
  },
  {
    name: "failed",
    status: 200,
    body: { outcome: "failed", bankBrandId: "wattle" },
    heading: "We couldn't connect Wattle Bank",
  },
  {
    name: "not valid",
    status: 400,
    body: problem(400, "This link does not work."),
    heading: "This link does not work",
  },
])(
  "the callback of a flow with the outcome $name gives its page and an action to the home page",
  async ({ status, body, heading }) => {
    serveSession();
    serveBanks();
    serveCallback(status, body);

    const router = renderApp("/connect/callback?response=jwt");

    await expect.element(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
    expect(router.state.location.searchStr).toBe("");
    await expect
      .element(main().getByRole("link", { name: "View your banks" }))
      .toHaveAttribute("href", "/home");
  },
);

// Verifies: DR-0907
test("the callback with no session shows the sign-in page", async () => {
  renderApp("/connect/callback?response=jwt");

  await expect.element(page.getByRole("heading", { level: 1, name: "Sign in" })).toBeVisible();
});

// Verifies: DR-1100, DR-1101
test("the home page lists the connections with the logo and the name of each bank", async () => {
  serveSession();
  serveConnections([
    {
      consentId: "c-2",
      bankBrandId: "redgum",
      brandName: "Redgum Bank",
      connectedAt: "2026-11-29T09:00:00Z",
      ...runStatus,
    },
    {
      consentId: "c-1",
      bankBrandId: "wattle",
      brandName: "Wattle Bank",
      logoPath,
      connectedAt: "2026-11-29T08:00:00Z",
      ...runStatus,
    },
  ]);

  renderApp("/home");

  const banks = page.getByRole("list", { name: "Your connected banks" }).getByRole("heading");
  await expect.element(banks.nth(1)).toBeVisible();
  expect(banks.elements().map((i) => i.textContent)).toEqual(["Redgum Bank", "Wattle Bank"]);
  expect(page.getByText("You haven't connected a bank yet.").elements()).toHaveLength(0);
});

// Verifies: DR-0217, DR-0218
describe.each(presets)("with the preset $name", (preset) => {
  test.each(["/connect/wattle", "/connect/wattle/notice/consent-1"])(
    "the page %s passes the accessibility checks and has no horizontal scroll at 320 CSS px",
    async (url) => {
      serveSession();
      serveBanks();
      await showPreset(preset, url);

      await expect
        .element(page.getByRole("heading", { level: 1, name: /Wattle Bank/ }))
        .toBeVisible();
      expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(narrowWidth);
      await expectNoAxeViolations(document.documentElement);
    },
  );

  test("the outcome page passes the accessibility checks", async () => {
    serveSession();
    serveBanks();
    serveCallback(200, { outcome: "cancelled", bankBrandId: "wattle" });
    await showPreset(preset, "/connect/callback?response=jwt");

    await expect.element(page.getByRole("heading", { level: 1 })).toBeVisible();
    await expectNoAxeViolations(document.documentElement);
  });
});

test("a keyboard user reaches each control of the consent page", async () => {
  serveSession();
  serveBanks();

  renderApp("/connect/wattle");
  await expect.element(main().getByRole("checkbox")).toBeVisible();
  main().getByRole("checkbox").element().focus();
  await userEvent.keyboard(" ");

  await expect.element(main().getByRole("checkbox", { name: "Transaction details" })).toBeChecked();
});
