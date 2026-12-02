import { expectNoAxeViolations } from "@cdr-lab/ui/test/checks";
import { describe, expect, test } from "vitest";
import { page } from "vitest/browser";

import type { Account, AccountDetail, Connection, Transaction } from "./api/client";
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

// Invented data, as the data recipient gives it.
const accountId = "9d8c7b6a-5f4e-4d3c-8b2a-1f0e9d8c7b6a";
const everyday: Account = {
  accountId,
  displayName: "Everyday",
  productCategory: "TRANS_AND_SAVINGS_ACCOUNTS",
  currentBalance: "1520.35",
  availableBalance: "1500.00",
  currency: "AUD",
};
const card: Account = {
  accountId: "1b2c3d4e-5f6a-4b7c-8d9e-0f1a2b3c4d5e",
  displayName: "Card",
  productCategory: "CRED_AND_CHRG_CARDS",
};

const wattle: Connection = {
  consentId: "c-1",
  bankBrandId: "wattle",
  brandName: "Wattle Bank",
  connectedAt: "2026-11-29T00:00:00Z",
  expiresAt: "2027-02-27T00:00:00Z",
  lastCollectedAt: "2026-11-29T00:00:05Z",
  lastRunAt: "2026-11-29T00:00:05Z",
  collecting: false,
  needsAttention: false,
  endedByBank: false,
  lastRunFailed: false,
  transactionsShared: true,
  accounts: [card, everyday],
};

function serveConnections(connections: Connection[]) {
  worker.use(http.get("/api/connections", ({ response }) => response(200).json({ connections })));
}

function serveAccount(detail: AccountDetail) {
  worker.use(http.get("/api/accounts/{accountId}", ({ response }) => response(200).json(detail)));
}

function transaction(index: number): Transaction {
  return {
    effectiveTime: new Date(Date.UTC(2026, 10, 28, 12) - index * 3_600_000).toISOString(),
    description: `Corner Coffee ${index}`,
    amount: "-4.50",
    currency: "AUD",
    pending: false,
  };
}

// serveTransactions gives the pages of 25 of the transactions, as the data recipient does.
function serveTransactions(transactions: Transaction[]) {
  const size = 25;
  worker.use(
    http.get("/api/accounts/{accountId}/transactions", ({ query, response }) => {
      const pageNumber = Number(query.get("page") ?? "1");
      return response(200).json({
        transactions: transactions.slice((pageNumber - 1) * size, pageNumber * size),
        totalRecords: transactions.length,
        totalPages: Math.ceil(transactions.length / size),
      });
    }),
  );
}

const main = () => page.getByRole("main");

// Verifies: DR-1102, DR-1104, DR-1106
test("the home page shows each account of a connection with its balances and a link to its page", async () => {
  serveSession();
  serveConnections([wattle]);

  renderApp("/home");

  const accounts = main().getByRole("list", { name: "Your accounts at Wattle Bank" });
  await expect.element(accounts).toBeVisible();
  const everydayItem = accounts.getByRole("listitem").nth(1);
  await expect.element(everydayItem.getByText("Everyday and savings accounts")).toBeVisible();
  await expect.element(everydayItem.getByText("$1,520.35")).toBeVisible();
  await expect.element(everydayItem.getByText("$1,500.00")).toBeVisible();
  await expect
    .element(accounts.getByRole("link", { name: "Everyday" }))
    .toHaveAttribute("href", `/accounts/${accountId}`);
  // The tests run in Australia/Perth (vitest.config.ts).
  await expect.element(main().getByText(/^Updated 29 November 2026, 8:00 am/)).toBeVisible();
  await expect.element(main().getByText("Sharing ends on 27 February 2027.")).toBeVisible();
});

// Verifies: DR-1103
test("the home page says that the brand is getting the data until the first run ends", async () => {
  serveSession();
  let calls = 0;
  worker.use(
    http.get("/api/connections", ({ response }) => {
      calls += 1;
      const { lastCollectedAt: _, ...collected } = wattle;
      const first = { ...collected, collecting: true, accounts: [] };
      return response(200).json({ connections: [calls === 1 ? first : wattle] });
    }),
  );

  renderApp("/home");

  await expect
    .element(main().getByText("Fernleaf is getting your data from Wattle Bank."))
    .toBeVisible();
  await expect.element(main().getByRole("link", { name: "Everyday" })).toBeVisible();
});

// Verifies: DR-1022, DR-0919
test("a connection that needs attention says that the bank stopped the sharing and offers to connect again", async () => {
  serveSession();
  serveConnections([{ ...wattle, needsAttention: true }]);

  renderApp("/home");

  await expect
    .element(main().getByText("Wattle Bank stopped the sharing with Fernleaf.", { exact: false }))
    .toBeVisible();
  await expect
    .element(main().getByRole("link", { name: "Connect Wattle Bank again" }))
    .toHaveAttribute("href", "/connect/wattle?replaces=c-1");
  await expect.element(main().getByRole("link", { name: "Everyday" })).toBeVisible();
});

// Verifies: DR-1258, DR-1259
test("a connection that the bank ended shows the accounts, says that the bank stopped the sharing, and links to the dashboard", async () => {
  serveSession();
  serveConnections([{ ...wattle, needsAttention: true, endedByBank: true }]);

  renderApp("/home");

  await expect
    .element(
      main().getByText(
        "Wattle Bank stopped the sharing with Fernleaf. Fernleaf keeps the data that it collected until 27 February 2027, or until you delete it.",
      ),
    )
    .toBeVisible();
  await expect
    .element(main().getByRole("link", { name: "Go to data sharing" }))
    .toHaveAttribute("href", "/data-sharing");
  expect(main().getByRole("link", { name: "Connect Wattle Bank again" }).elements()).toHaveLength(
    0,
  );
  expect(main().getByText("Sharing ends on", { exact: false }).elements()).toHaveLength(0);
  await expect.element(main().getByRole("link", { name: "Everyday" })).toBeVisible();
});

// Verifies: DR-1107, DR-1108, DR-1109, DR-1110, DR-1111, DR-1113
test("the page of an account shows its balances and its transactions in pages of 25, the newest first", async () => {
  serveSession();
  serveAccount({ account: everyday, connection: wattle });
  const pending: Transaction = {
    effectiveTime: "2026-11-28T13:00:00Z",
    description: "Corner Bakery",
    amount: "-12.00",
    currency: "AUD",
    pending: true,
  };
  const salary = { ...transaction(1), description: "Salary", amount: "2500.00" };
  serveTransactions([pending, salary, ...Array.from({ length: 24 }, (_, i) => transaction(i + 2))]);

  renderApp(`/accounts/${accountId}`);

  await expect.element(page.getByRole("heading", { level: 1, name: "Everyday" })).toBeVisible();
  await expect.element(main().getByText("Wattle Bank")).toBeVisible();
  await expect.element(main().getByText("$1,520.35")).toBeVisible();
  const items = main().getByRole("region", { name: "Transactions" }).getByRole("listitem");
  await expect
    .element(items.first())
    .toHaveTextContent("28 November 2026Corner BakeryPending-$12.00");
  await expect.element(items.nth(1)).toHaveTextContent("28 November 2026Salary+$2,500.00");
  expect(items.elements()).toHaveLength(25);
  await expect.element(main().getByText("Page 1 of 2")).toBeVisible();

  await main().getByRole("button", { name: "Next page" }).click();

  await expect.element(main().getByText("Page 2 of 2")).toBeVisible();
  await expect.element(items.first()).toHaveTextContent("27 November 2026Corner Coffee 25-$4.50");
});

// Verifies: DR-1108
test("the page of an account says when the member did not share the transactions", async () => {
  serveSession();
  serveAccount({ account: everyday, connection: { ...wattle, transactionsShared: false } });

  renderApp(`/accounts/${accountId}`);

  await expect
    .element(main().getByText("You did not share the transactions of Wattle Bank with Fernleaf."))
    .toBeVisible();
});

// Verifies: DR-1112
test("the page of an account says when the bank gave no transactions", async () => {
  serveSession();
  serveAccount({ account: everyday, connection: wattle });
  serveTransactions([]);

  renderApp(`/accounts/${accountId}`);

  await expect
    .element(main().getByText("Wattle Bank gave no transactions of this account", { exact: false }))
    .toBeVisible();
});

// Verifies: DR-1114
test("the page of an account that the member does not have is the not found page", async () => {
  serveSession();
  worker.use(
    http.get("/api/accounts/{accountId}", ({ response }) =>
      response(404).json({ type: "about:blank", title: "Not Found", status: 404, detail: "No." }),
    ),
  );

  renderApp(`/accounts/${accountId}`);

  await expect
    .element(page.getByRole("heading", { level: 1, name: "Page not found" }))
    .toBeVisible();
});

// Verifies: DR-1004, DR-1006
test("get new data starts a run and shows the data of the run when it ends", async () => {
  serveSession();
  serveTransactions([transaction(1)]);
  let runs = 0;
  let reads = 0;
  worker.use(
    http.post("/api/connections/{consentId}/collection-runs", ({ params, response }) => {
      runs += params.consentId === "c-1" ? 1 : 0;
      return response(202).json({ started: true });
    }),
    http.get("/api/accounts/{accountId}", ({ response }) => {
      reads += 1;
      const ended = runs > 0 && reads >= 2;
      return response(200).json({
        account: ended ? { ...everyday, currentBalance: "1400.00" } : everyday,
        connection: ended ? { ...wattle, lastRunAt: "2026-11-29T01:00:00Z" } : wattle,
      });
    }),
  );

  renderApp(`/accounts/${accountId}`);
  await main().getByRole("button", { name: "Get new data" }).click();

  await expect.element(main().getByText("$1,400.00")).toBeVisible();
  expect(runs).toBe(1);
  await expect.element(main().getByRole("button", { name: "Get new data" })).toBeEnabled();
  expect(main().getByRole("alert").elements()).toHaveLength(0);
});

// Verifies: DR-1024
test("a run that the member started and that fails shows a message and keeps the data", async () => {
  serveSession();
  serveTransactions([transaction(1)]);
  let started = false;
  worker.use(
    http.post("/api/connections/{consentId}/collection-runs", ({ response }) => {
      started = true;
      return response(202).json({ started: true });
    }),
    http.get("/api/accounts/{accountId}", ({ response }) =>
      response(200).json({
        account: everyday,
        connection: started
          ? { ...wattle, lastRunAt: "2026-11-29T01:00:00Z", lastRunFailed: true }
          : wattle,
      }),
    ),
  );

  renderApp(`/accounts/${accountId}`);
  await main().getByRole("button", { name: "Get new data" }).click();

  await expect
    .element(main().getByText("Fernleaf could not get new data from Wattle Bank"))
    .toBeVisible();
  await expect.element(main().getByText("$1,520.35")).toBeVisible();
});

// Verifies: DR-1005
test("get new data soon after a run says the time from which the member can ask again", async () => {
  serveSession();
  serveAccount({ account: everyday, connection: wattle });
  serveTransactions([]);
  worker.use(
    http.post("/api/connections/{consentId}/collection-runs", ({ response }) =>
      response(200).json({
        started: false,
        availableAt: new Date(Date.now() + 11_500).toISOString(),
      }),
    ),
  );

  renderApp(`/accounts/${accountId}`);
  await main().getByRole("button", { name: "Get new data" }).click();

  await expect
    .element(main().getByText("You can ask again in 12 seconds.", { exact: false }))
    .toBeVisible();
});

// Verifies: DR-1345
test("get all transactions asks for a run of the full window of the bank", async () => {
  serveSession();
  serveAccount({ account: everyday, connection: wattle });
  serveTransactions([]);
  let window: string | null = null;
  worker.use(
    http.post("/api/connections/{consentId}/collection-runs", ({ request, response }) => {
      window = new URL(request.url).searchParams.get("window");
      return response(202).json({ started: true });
    }),
  );

  renderApp(`/accounts/${accountId}`);
  await main().getByRole("button", { name: "Get all transactions" }).click();

  await expect.poll(() => window).toBe("full");
});

// Verifies: DR-1021
test("the page of an account of a connection that needs attention has no action to get new data", async () => {
  serveSession();
  serveAccount({ account: everyday, connection: { ...wattle, needsAttention: true } });
  serveTransactions([]);

  renderApp(`/accounts/${accountId}`);

  await expect.element(page.getByRole("heading", { level: 1, name: "Everyday" })).toBeVisible();
  expect(main().getByRole("button", { name: "Get new data" }).elements()).toHaveLength(0);
});

// Verifies: DR-1258
test("the page of an account of a connection that the bank ended has no action to get new data", async () => {
  serveSession();
  serveAccount({ account: everyday, connection: { ...wattle, endedByBank: true } });
  serveTransactions([]);

  renderApp(`/accounts/${accountId}`);

  await expect.element(page.getByRole("heading", { level: 1, name: "Everyday" })).toBeVisible();
  expect(main().getByRole("button", { name: "Get new data" }).elements()).toHaveLength(0);
});

// Verifies: DR-0216, DR-0217, DR-0218
describe.each(presets)("with the preset $name", (preset) => {
  test.each([
    ["/home", "Your banks"],
    [`/accounts/${accountId}`, "Everyday"],
  ])(
    "the page %s passes the accessibility checks and has no horizontal scroll at 320 and 1280 CSS px",
    async (url, heading) => {
      serveSession();
      serveConnections([
        wattle,
        { ...wattle, consentId: "c-2", needsAttention: true },
        { ...wattle, consentId: "c-3", endedByBank: true },
      ]);
      serveAccount({ account: everyday, connection: wattle });
      serveTransactions([transaction(1), { ...transaction(2), pending: true }]);
      await showPreset(preset, url);

      await expect.element(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
      await expect.element(main().getByText("$1,520.35").first()).toBeVisible();
      expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(narrowWidth);
      await expectNoAxeViolations(document.documentElement);

      await page.viewport(wideWidth, 800);
      expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(wideWidth);
      await expectNoAxeViolations(document.documentElement);
    },
  );
});
