import { expectNoAxeViolations } from "@cdr-lab/ui/test/checks";
import { describe, expect, test } from "vitest";
import { page, type Locator } from "vitest/browser";

import type { ConsentSummary } from "./api/client";
import { definitionOf } from "@cdr-lab/web-platform/test/shell";
import {
  http,
  narrowWidth,
  presets,
  renderApp,
  serveSession,
  showPreset,
  wideWidth,
  worker,
} from "./test/app";

// Invented consents, as the data recipient gives them. The tests run in Australia/Perth (vitest.config.ts).
const collected = {
  firstCollectedAt: "2026-11-29T00:00:05Z",
  lastCollectedAt: "2026-11-30T19:00:05Z",
  collections: 3,
};

const active: ConsentSummary = {
  consentId: "c-1",
  bankBrandId: "wattle",
  brandName: "Wattle Bank",
  status: "active",
  givenAt: "2026-11-29T00:00:00Z",
  sharingDays: 90,
  consentVersion: 1,
  expiresAt: "2027-02-27T00:00:00Z",
  dataClusters: [
    { scope: "bank:accounts.basic:read", ...collected },
    { scope: "bank:transactions:read", ...collected },
  ],
};

const withdrawn: ConsentSummary = {
  consentId: "c-0",
  bankBrandId: "redgum",
  brandName: "Redgum Bank",
  status: "withdrawn",
  givenAt: "2026-11-01T00:00:00Z",
  sharingDays: 30,
  consentVersion: 1,
  expiresAt: "2026-12-01T00:00:00Z",
  endedAt: "2026-11-10T02:30:00Z",
  dataDeletedAt: "2026-11-10T02:31:00Z",
  dataClusters: [{ scope: "bank:accounts.basic:read", ...collected }],
};

const notConnected: ConsentSummary = {
  consentId: "c-2",
  bankBrandId: "harbour",
  brandName: "Harbour Bank",
  status: "not_connected",
  givenAt: "2026-11-30T00:00:00Z",
  sharingDays: 180,
  consentVersion: 1,
  endedAt: "2026-11-30T00:01:00Z",
  dataClusters: [{ scope: "bank:accounts.basic:read", collections: 0 }],
};

function serveConsents(consents: ConsentSummary[]) {
  worker.use(http.get("/api/consents", ({ response }) => response(200).json({ consents })));
}

const main = () => page.getByRole("main");
const card = (name: string) => main().getByRole("article", { name });
// The value of the term in the description lists of the article, when it shows.
async function expectValue(within: Locator, term: string, expected: string | RegExp) {
  await expect.poll(() => definitionOf(within.element(), term).textContent).toMatch(expected);
}

// Verifies: DR-1155, DR-1157, DR-1158, DR-1161
test("the dashboard shows the current consents first, then the ended consents", async () => {
  serveSession();
  serveConsents([notConnected, active, withdrawn]);

  renderApp("/data-sharing");

  await expect.element(page.getByRole("heading", { level: 1, name: "Data sharing" })).toBeVisible();
  const current = main().getByRole("region", { name: "Current consents" });
  const ended = main().getByRole("region", { name: "Ended consents" });
  await expect.element(current.getByRole("article", { name: "Wattle Bank" })).toBeVisible();
  expect(current.getByRole("article").elements()).toHaveLength(1);
  expect(ended.getByRole("article").elements()).toHaveLength(2);
  await expect.element(ended.getByRole("article").first()).toHaveAccessibleName("Harbour Bank");
  await expect.element(ended.getByRole("article").nth(1)).toHaveAccessibleName("Redgum Bank");
});

// Verifies: DR-1163, DR-1168, DR-1169, DR-1170, DR-1171, DR-1172, DR-1173
test("an active consent shows what the member agreed to, for how long, and each collection", async () => {
  serveSession();
  serveConsents([active]);

  renderApp("/data-sharing");

  const wattle = card("Wattle Bank");
  await expect.element(wattle.getByText("Active", { exact: true })).toBeVisible();
  await expectValue(wattle, "Consent given", /^29 November 2026, 8:00:00 am/);
  await expectValue(wattle, "Sharing period", "3 months (90 days)");
  await expectValue(wattle, "Sharing ends", "27 February 2027");
  await expect.element(wattle.getByText("Account name, type and balance")).toBeVisible();
  await expect
    .element(wattle.getByText("Name of account, Type of account, Account balance"))
    .toBeVisible();
  await expect.element(wattle.getByText("Transaction details")).toBeVisible();
  await expect
    .element(wattle.getByText("We use your data only to show your accounts", { exact: false }))
    .toBeVisible();
  await expect
    .element(
      wattle.getByText(
        "We collect your data one time each day, and also when you ask for new data.",
      ),
    )
    .toBeVisible();
  const accounts = wattle.getByRole("region", { name: "Account name, type and balance" });
  await expectValue(accounts, "First collected", /^29 November 2026, 8:00:05 am/);
  await expectValue(accounts, "Last collected", /^1 December 2026, 3:00:05 am/);
  await expectValue(accounts, "Successful collections", "3");
});

// Verifies: DR-1162, DR-1172, DR-1174
test("a consent in the authorisation flow says that the date shows when the bank completes the connection", async () => {
  serveSession();
  const { endedAt: _, ...pending } = notConnected;
  serveConsents([{ ...pending, status: "waiting", brandName: "Wattle Bank" }]);

  renderApp("/data-sharing");

  const wattle = card("Wattle Bank");
  await expect.element(wattle.getByText("Waiting for the bank")).toBeVisible();
  await expectValue(
    wattle,
    "Sharing ends",
    "We show the date when Wattle Bank completes the connection.",
  );
  await expect.element(wattle.getByText("We do not collect your data.")).toBeVisible();
  await expect.element(wattle.getByText("No data collected")).toBeVisible();
});

// Verifies: DR-1164
test("a consent that needs attention says that the bank stopped the sharing", async () => {
  serveSession();
  serveConsents([{ ...active, status: "needs_attention" }]);

  renderApp("/data-sharing");

  const wattle = card("Wattle Bank");
  await expect.element(wattle.getByText("Needs attention")).toBeVisible();
  await expect.element(wattle.getByText("Wattle Bank stopped the sharing.")).toBeVisible();
  await expectValue(wattle, "Sharing ends", "27 February 2027");
  await expect.element(wattle.getByText("We do not collect your data.")).toBeVisible();
});

// Verifies: DR-1254, DR-1255, DR-1172
test("a consent that the bank ended says that the brand keeps the data until the member deletes it", async () => {
  serveSession();
  serveConsents([
    { ...active, status: "ended_by_bank", collectionEndedAt: "2026-12-02T01:15:00Z" },
  ]);

  renderApp("/data-sharing");

  const current = main().getByRole("region", { name: "Current consents" });
  const wattle = current.getByRole("article", { name: "Wattle Bank" });
  await expect.element(wattle).toBeVisible();
  // The status badge is beside the name of the bank, and the time of the notice has the same term.
  expect(wattle.element().querySelector(".connection-bank")?.textContent).toContain(
    "Ended by the bank",
  );
  await expect
    .element(
      wattle.getByText(
        "Wattle Bank stopped the sharing. Fernleaf keeps your data until 27 February 2027, or until you delete it.",
      ),
    )
    .toBeVisible();
  await expectValue(wattle, "Ended by the bank", /^2 December 2026, 9:15:00 am/);
  await expectValue(wattle, "Data kept until", "27 February 2027");
  await expect.element(wattle.getByText("We do not collect your data.")).toBeVisible();
  await expect.element(wattle.getByRole("button", { name: "Delete data" })).toBeVisible();
  expect(wattle.getByRole("button", { name: "Stop sharing" }).elements()).toHaveLength(0);
});

// Verifies: DR-1255
test("a consent that the bank ended shows the time of the notice also after its end", async () => {
  serveSession();
  serveConsents([{ ...withdrawn, collectionEndedAt: "2026-11-09T01:15:00Z" }]);

  renderApp("/data-sharing");

  const redgum = card("Redgum Bank");
  await expectValue(redgum, "Ended by the bank", /^9 November 2026, 9:15:00 am/);
  await expectValue(redgum, "Withdrawn", /^10 November 2026, 10:30:00 am/);
});

// Verifies: DR-1165, DR-1166, DR-1167, DR-1175
describe("an ended consent shows the time of its end and of the deletion", () => {
  test.each([
    {
      consent: withdrawn,
      status: "Withdrawn",
      term: "Withdrawn",
      time: /^10 November 2026, 10:30:00 am/,
    },
    {
      consent: { ...withdrawn, status: "expired" as const, endedAt: "2026-12-01T00:00:00Z" },
      status: "Expired",
      term: "Expired",
      time: /^1 December 2026, 8:00:00 am/,
    },
    {
      consent: notConnected,
      status: "Not connected",
      term: "Ended",
      time: /^30 November 2026, 8:01:00 am/,
    },
  ])("$status", async ({ consent, status, term, time }) => {
    serveSession();
    serveConsents([consent]);

    renderApp("/data-sharing");

    const ended = card(consent.brandName);
    await expect.element(ended.getByText(status, { exact: true }).first()).toBeVisible();
    await expectValue(ended, term, time);
    await expect.element(ended.getByText("We do not collect your data.")).toBeVisible();
  });

  test("the deletion", async () => {
    serveSession();
    const { dataDeletedAt: _, ...notDeleted } = withdrawn;
    serveConsents([withdrawn, { ...notDeleted, consentId: "c-3", brandName: "Kestrel Bank" }]);

    renderApp("/data-sharing");

    await expectValue(card("Redgum Bank"), "Data deleted", /^10 November 2026, 10:31:00 am/);
    await expect
      .element(
        card("Kestrel Bank").getByText(
          "We delete your data within 1 hour of the end of the consent.",
        ),
      )
      .toBeVisible();
  });
});

// Verifies: DR-1176
test("the dashboard has no amendment and no election to delete", async () => {
  serveSession();
  serveConsents([active]);

  renderApp("/data-sharing");

  await expect.element(card("Wattle Bank")).toBeVisible();
  // The only action of a current consent is the withdrawal (DR-1178).
  expect(
    main()
      .getByRole("button")
      .elements()
      .map((button) => button.textContent),
  ).toEqual(["Stop sharing"]);
});

// Verifies: DR-1159
test("a member with no consent sees that they share no data, and the action to connect a bank", async () => {
  serveSession();
  serveConsents([]);

  renderApp("/data-sharing");

  await expect.element(main().getByText("You share no data with Fernleaf.")).toBeVisible();
  await expect
    .element(main().getByRole("link", { name: "Connect a bank" }))
    .toHaveAttribute("href", "/connect");
});

// Verifies: DR-1177, DR-1303, DR-1304
test.each([[[active]], [[]]])(
  "the dashboard gives the copies of the records, also with no consent",
  async (consents) => {
    serveSession();
    serveConsents(consents);

    renderApp("/data-sharing");

    const records = main().getByRole("region", { name: "Your records" });
    await expect
      .element(
        records.getByText(
          "You can get copies of the records of your consents and of our collections of your data at any " +
            "time, at no cost. Download or print them here, or send an email to cdr@fernleaf.test.",
        ),
      )
      .toBeVisible();
    const download = records.getByRole("link", { name: "Download records" });
    await expect.element(download).toHaveAttribute("href", "/api/records");
    await expect.element(download).toHaveAttribute("download");
    await expect
      .element(records.getByRole("link", { name: "Print records" }))
      .toHaveAttribute("href", "/data-sharing/records");
  },
);

// Verifies: DR-1303
test("the section of the records is after the groups of consents", async () => {
  serveSession();
  serveConsents([active, withdrawn]);

  renderApp("/data-sharing");

  // The section of the records shows before the consents load. Wait for the last group of consents.
  await expect.element(main().getByRole("region", { name: "Ended consents" })).toBeVisible();
  const headings = [...document.querySelectorAll("main h2")].map((h) => h.textContent);
  expect(headings).toEqual(["Current consents", "Ended consents", "Your records"]);
});

// Verifies: DR-0221
test("the header of a signed-in page has a link to the dashboard", async () => {
  serveSession();
  serveConsents([]);

  renderApp("/home");

  await expect
    .element(
      page.getByRole("navigation", { name: "Main" }).getByRole("link", { name: "Data sharing" }),
    )
    .toHaveAttribute("href", "/data-sharing");
});

// Verifies: DR-0213, DR-1156
test("the dashboard needs a session", async () => {
  renderApp("/data-sharing");

  await expect.element(page.getByRole("heading", { level: 1, name: "Sign in" })).toBeVisible();
});

// Verifies: DR-0216, DR-0217, DR-0218
describe.each(presets)("the dashboard of $name", (preset) => {
  test.each([narrowWidth, wideWidth])("passes the automated checks at %i px", async (width) => {
    await page.viewport(width, 900);
    serveSession();
    serveConsents([
      active,
      { ...active, consentId: "c-4", status: "needs_attention" },
      withdrawn,
      notConnected,
    ]);

    await showPreset(preset, "/data-sharing");

    await expect.element(card("Redgum Bank")).toBeVisible();
    expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(width);
    await expectNoAxeViolations(document.documentElement);
  });
});
