import { expectNoAxeViolations } from "@cdr-lab/ui/test/checks";
import { definitionOf } from "@cdr-lab/web-platform/test/shell";
import { describe, expect, test, vi } from "vitest";
import { page } from "vitest/browser";

import type { RecordsCopy } from "./api/client";
import { browser } from "./navigation";
import {
  http,
  narrowWidth,
  presets,
  renderApp,
  serveNoMemberDetails,
  serveSession,
  showPreset,
  wideWidth,
  worker,
} from "./test/app";

// An invented copy, as the data recipient gives it. The tests run in Australia/Perth (vitest.config.ts).
const copy: RecordsCopy = {
  formatVersion: 1,
  brandName: "Fernleaf",
  accreditationNumber: "ADR-000001",
  createdAt: "2026-11-30T04:00:00Z",
  consents: [
    {
      consentId: "c-2",
      bankBrandId: "harbour",
      scopes: ["bank:accounts.basic:read"],
      dataClusters: [{ title: "Account name and type", permissions: ["Name of account"] }],
      use: "Fernleaf shows your accounts in one place.",
      sharingDays: 30,
      sharingPeriod: "1 month (30 days)",
      consentVersion: 3,
      status: "not_connected",
      statusText: "Not connected",
      records: [
        {
          kind: "consent_given",
          recordedAt: "2026-11-30T01:00:00Z",
          occurredAt: "2026-11-30T00:59:00Z",
        },
        {
          kind: "authorisation_not_granted",
          recordedAt: "2026-11-30T01:05:00Z",
          occurredAt: "2026-11-30T01:04:00Z",
          errorCode: "access_denied",
        },
      ],
    },
    {
      consentId: "c-1",
      bankBrandId: "wattle",
      bankName: "Wattle Bank",
      scopes: ["bank:accounts.basic:read", "bank:transactions:read"],
      dataClusters: [
        { title: "Account name and type", permissions: ["Name of account", "Type of account"] },
        { title: "Transaction details", permissions: ["Incoming and outgoing transactions"] },
      ],
      use: "Fernleaf shows your accounts and transactions in one place.",
      sharingDays: 90,
      sharingPeriod: "3 months (90 days)",
      consentVersion: 3,
      cdrArrangementId: "arr-1",
      status: "withdrawn",
      statusText: "Withdrawn",
      records: [
        {
          kind: "consent_given",
          recordedAt: "2026-11-29T00:00:01Z",
          occurredAt: "2026-11-29T00:00:00Z",
          replacesConsentId: "c-0",
        },
        {
          kind: "authorisation_granted",
          recordedAt: "2026-11-29T00:01:00Z",
          occurredAt: "2026-11-29T00:01:00Z",
          cdrArrangementId: "arr-1",
          expiresAt: "2027-02-27T00:01:00Z",
        },
        {
          kind: "notification_sent",
          recordedAt: "2026-11-29T00:01:05Z",
          occurredAt: "2026-11-29T00:01:04Z",
          notificationKind: "receipt_consent",
        },
        {
          kind: "collection_succeeded",
          recordedAt: "2026-11-29T00:02:00Z",
          occurredAt: "2026-11-29T00:01:59Z",
          startedAt: "2026-11-29T00:01:30Z",
          trigger: "first",
          accounts: 1,
          transactions: 2,
        },
        {
          kind: "collection_failed",
          recordedAt: "2026-11-29T19:00:10Z",
          occurredAt: "2026-11-29T19:00:09Z",
          startedAt: "2026-11-29T19:00:00Z",
          trigger: "scheduled",
          reason: "bank_unavailable",
        },
        {
          kind: "notice_from_bank",
          recordedAt: "2026-11-30T02:00:00Z",
          occurredAt: "2026-11-30T02:00:00Z",
          dataHolderBrandId: "wattle",
          dataHolderBrandName: "Wattle Bank",
        },
        {
          kind: "consent_withdrawn",
          recordedAt: "2026-11-30T02:30:01Z",
          occurredAt: "2026-11-30T02:30:00Z",
          method: "dashboard",
          ended: ["use"],
        },
        {
          kind: "data_deleted",
          recordedAt: "2026-11-30T02:30:02Z",
          occurredAt: "2026-11-30T02:30:02Z",
        },
        {
          kind: "consent_expired",
          recordedAt: "2026-11-30T03:00:00Z",
          occurredAt: "2026-11-30T03:00:00Z",
        },
      ],
    },
  ],
  recordsWithNoContent: [
    {
      paragraphs: ["d", "da"],
      record: "CDR complaint data and CDR consumer complaints",
      content: "None",
      reason: "The brand keeps no record of complaints in the lab.",
    },
    {
      paragraphs: ["f"],
      record: "Elections to delete, and withdrawals of those elections",
      content: "None",
      reason: "The brand deletes all redundant data, so the member makes no election.",
    },
    {
      paragraphs: ["m"],
      record: "Terms and conditions",
      content: "None",
      reason: "The brand has no terms and conditions.",
      link: "https://fernleaf.example/cdr-policy",
    },
  ],
};

function serveRecords(records: RecordsCopy = copy) {
  worker.use(http.get("/api/records", ({ response }) => response(200).json(records)));
}

const main = () => page.getByRole("main");
const consent = (name: string) => main().getByRole("region", { name });
const recordsOf = (name: string) => [
  ...consent(name).element().querySelectorAll<HTMLElement>(".record"),
];
function itemAt<T>(list: readonly T[], index: number): T {
  const item = list[index];
  if (item === undefined) throw new Error(`the list has no item ${index}`);
  return item;
}
const valueOf = (container: Element, term: string) =>
  definitionOf(container, term).textContent ?? "";

// Verifies: DR-1311, DR-1313, DR-1318
test("the printable page gives the brand, the accreditation number and the time of the copy", async () => {
  serveSession();
  serveRecords();

  renderApp("/data-sharing/records");

  await expect.element(page.getByRole("heading", { level: 1, name: "Your records" })).toBeVisible();
  await expect.element(main().getByText("ADR-000001")).toBeVisible();
  const content = main().element();
  expect(valueOf(content, "Data recipient")).toBe("Fernleaf");
  expect(valueOf(content, "Accreditation number")).toBe("ADR-000001");
  expect(valueOf(content, "Copy made")).toMatch(/^30 November 2026, 12:00:00 pm/);
});

// Verifies: DR-1311, DR-1314, DR-1315
test("the printable page gives each consent in the sequence of the copy, with its items", async () => {
  serveSession();
  serveRecords();

  renderApp("/data-sharing/records");

  await expect.element(consent("Wattle Bank")).toBeVisible();
  const headings = [...document.querySelectorAll("main h2")].map((h) => h.textContent);
  expect(headings).toEqual(["harbour", "Wattle Bank", "Records that we do not keep"]);

  const wattle = consent("Wattle Bank").element();
  expect(valueOf(wattle, "Consent ID")).toBe("c-1");
  expect(valueOf(wattle, "Bank brand ID")).toBe("wattle");
  expect(valueOf(wattle, "Status")).toBe("Withdrawn");
  expect(valueOf(wattle, "Sharing period")).toBe("3 months (90 days)");
  expect(valueOf(wattle, "Version of the consent text")).toBe("3");
  expect(valueOf(wattle, "Arrangement ID")).toBe("arr-1");
  expect(valueOf(wattle, "Scopes")).toBe("bank:accounts.basic:read, bank:transactions:read");
  expect(wattle.textContent).toContain(
    "Fernleaf shows your accounts and transactions in one place.",
  );
  expect(wattle.textContent).toContain("Name of account, Type of account");
  expect(wattle.textContent).toContain("Incoming and outgoing transactions");

  // A consent with no authorisation has no arrangement ID.
  const harbour = consent("harbour").element();
  expect(() => definitionOf(harbour, "Arrangement ID")).toThrow("no value for Arrangement ID");
});

// Verifies: DR-1311, DR-1316, DR-1317, DR-1319, DR-1320, DR-1321, DR-1322, DR-1323, DR-1324, DR-1325, DR-1326, DR-1327, DR-1328
test("the printable page gives each record of a consent, the oldest first, with its items and its two times", async () => {
  serveSession();
  serveRecords();

  renderApp("/data-sharing/records");

  await expect.element(consent("Wattle Bank")).toBeVisible();
  const records = recordsOf("Wattle Bank");
  expect(records.map((r) => r.querySelector(".record-name")?.textContent)).toEqual([
    "You gave the consent",
    "The bank gave the authorisation",
    "We sent you an email",
    "We collected your data",
    "A collection of your data failed",
    "The bank ended the sharing",
    "You withdrew the consent",
    "We deleted your collected data",
    "The consent expired",
  ]);
  const given = itemAt(records, 0);
  const granted = itemAt(records, 1);
  const email = itemAt(records, 2);
  const succeeded = itemAt(records, 3);
  const failed = itemAt(records, 4);
  const notice = itemAt(records, 5);
  const withdrawn = itemAt(records, 6);
  for (const record of records) {
    expect(valueOf(record, "Time of the event")).toMatch(/^\d+ \w+ 20\d\d, .* UTC\+8/);
    expect(valueOf(record, "Recorded")).toMatch(/^\d+ \w+ 20\d\d, .* UTC\+8/);
  }
  expect(valueOf(given, "Time of the event")).toMatch(/^29 November 2026, 8:00:00 am/);
  expect(valueOf(given, "Recorded")).toMatch(/^29 November 2026, 8:00:01 am/);
  expect(valueOf(given, "Replaces consent")).toBe("c-0");
  expect(valueOf(granted, "Arrangement ID")).toBe("arr-1");
  expect(valueOf(granted, "Consent expires")).toMatch(/^27 February 2027, 8:01:00 am/);
  expect(valueOf(email, "Email")).toBe("CDR receipt of the consent");
  expect(valueOf(succeeded, "Started")).toMatch(/^29 November 2026, 8:01:30 am/);
  expect(valueOf(succeeded, "Trigger")).toBe("First collection after the connection");
  expect(valueOf(succeeded, "Accounts")).toBe("1");
  expect(valueOf(succeeded, "Transactions")).toBe("2");
  expect(valueOf(failed, "Trigger")).toBe("Daily collection");
  expect(valueOf(failed, "Reason")).toBe("The bank was not available.");
  expect(valueOf(notice, "Bank")).toBe("Wattle Bank");
  expect(valueOf(withdrawn, "Method")).toBe("On the dashboard");
  expect(valueOf(withdrawn, "Consents ended")).toBe("The use consent");

  const notGranted = itemAt(recordsOf("harbour"), 1);
  expect(notGranted.querySelector(".record-name")?.textContent).toBe(
    "The connection ended with no authorisation",
  );
  expect(valueOf(notGranted, "Error code")).toBe("access_denied");
});

// Verifies: DR-1325
test("the printable page names the new consent of a replacement", async () => {
  serveSession();
  const wattle = itemAt(copy.consents, 1);
  serveRecords({
    ...copy,
    consents: [
      {
        ...wattle,
        records: [
          {
            kind: "consent_withdrawn",
            recordedAt: "2026-11-30T02:30:01Z",
            occurredAt: "2026-11-30T02:30:00Z",
            method: "replacement",
            replacedBy: "c-3",
            ended: ["collection", "use"],
          },
        ],
      },
    ],
  });

  renderApp("/data-sharing/records");

  await expect.element(consent("Wattle Bank")).toBeVisible();
  const withdrawn = itemAt(recordsOf("Wattle Bank"), 0);
  expect(valueOf(withdrawn, "Method")).toBe("A new connection, consent c-3");
  expect(valueOf(withdrawn, "Consents ended")).toBe("The collection consent and the use consent");
});

// Verifies: DR-1329, DR-1330, DR-1331
test("the printable page gives the records with no content, with the reason", async () => {
  serveSession();
  serveRecords();

  renderApp("/data-sharing/records");

  const none = main().getByRole("region", { name: "Records that we do not keep" });
  await expect.element(none).toBeVisible();
  const items = [...none.element().querySelectorAll("li")].map((li) => li.textContent);
  expect(items).toEqual([
    "CDR complaint data and CDR consumer complaints (rule 9.3(2)(d) and (da)): None. The brand keeps no " +
      "record of complaints in the lab.",
    "Elections to delete, and withdrawals of those elections (rule 9.3(2)(f)): None. The brand deletes all " +
      "redundant data, so the member makes no election.",
    "Terms and conditions (rule 9.3(2)(m)): None. The brand has no terms and conditions. " +
      "https://fernleaf.example/cdr-policy",
  ]);
  await expect
    .element(none.getByRole("link", { name: "https://fernleaf.example/cdr-policy" }))
    .toHaveAttribute("href", "https://fernleaf.example/cdr-policy");
});

// Verifies: DR-1311
test("the action Print opens the print dialog of the browser", async () => {
  serveSession();
  serveRecords();
  const print = vi.spyOn(browser, "print").mockImplementation(() => undefined);

  renderApp("/data-sharing/records");

  await page.getByRole("button", { name: "Print" }).click();
  expect(print).toHaveBeenCalledOnce();
});

// Verifies: DR-1312
test("on paper, the printable page has no header, no footer and no action", async () => {
  serveSession();
  serveRecords();
  renderApp("/data-sharing/records");
  await expect.element(consent("Wattle Bank")).toBeVisible();

  const hidden = [
    document.querySelector(".app-header"),
    document.querySelector("footer"),
    document.querySelector(".app-skip"),
    ...document.querySelectorAll(".records-actions"),
  ];
  expect(hidden).not.toContain(null);
  expect(hidden.length).toBeGreaterThan(3);
  // The media query of the print rules applies at a print of the page only, so the test reads the rules.
  const rules = [...document.styleSheets].flatMap((sheet) => Array.from(sheet.cssRules));
  const print = rules.filter((rule): rule is CSSMediaRule => rule instanceof CSSMediaRule);
  const printText = print
    .filter((rule) => rule.conditionText === "print")
    .map((rule) => rule.cssText)
    .join("\n");
  for (const selector of [".app-header", ".cp-footer", ".app-skip", ".records-actions"]) {
    expect(printText).toContain(selector);
  }
  expect(printText).toContain("break-inside: avoid");
});

test("the printable page says when it cannot get the records", async () => {
  serveSession();
  worker.use(http.untyped.get("/api/records", () => new Response(null, { status: 500 })));

  renderApp("/data-sharing/records");

  await expect.element(page.getByText("We could not get your records")).toBeVisible();
});

// Verifies: DR-0213, DR-1307
test("the printable page needs a session", async () => {
  renderApp("/data-sharing/records");

  await expect.element(page.getByRole("heading", { level: 1, name: "Sign in" })).toBeVisible();
});

// Verifies: DR-1307
test("the printable page needs the member details", async () => {
  serveSession();
  serveNoMemberDetails();
  serveRecords();

  renderApp("/data-sharing/records");

  await expect.element(page.getByRole("heading", { level: 1, name: "Your details" })).toBeVisible();
});

// Verifies: DR-0216, DR-0217, DR-0218
describe.each(presets)("the printable page of $name", (preset) => {
  test.each([narrowWidth, wideWidth])("passes the automated checks at %i px", async (width) => {
    await page.viewport(width, 900);
    serveSession();
    serveRecords();

    await showPreset(preset, "/data-sharing/records");

    await expect.element(consent("Wattle Bank")).toBeVisible();
    expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(width);
    await expectNoAxeViolations(document.documentElement);
  });
});
