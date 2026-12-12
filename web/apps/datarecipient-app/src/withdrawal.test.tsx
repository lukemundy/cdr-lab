import { expectNoAxeViolations } from "@cdr-lab/ui/test/checks";
import { describe, expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { type ConsentSummary, sessionEndedType } from "./api/client";
import {
  http,
  narrowWidth,
  presets,
  renderApp,
  serveSession,
  showPreset,
  worker,
} from "./test/app";
import { deletionConsequences, withdrawalConsequences } from "./withdrawal";

// Invented consents, as the data recipient returns them.
function consent(consentId: string, changes: Partial<ConsentSummary> = {}): ConsentSummary {
  return {
    consentId,
    bankBrandId: "wattle",
    brandName: "Wattle Bank",
    status: "active",
    givenAt: "2026-11-29T00:00:00Z",
    sharingDays: 90,
    consentVersion: 1,
    expiresAt: "2027-02-27T00:00:00Z",
    dataClusters: [{ scope: "bank:accounts.basic:read", collections: 0 }],
    ...changes,
  };
}

const withdraw = (consents: ConsentSummary[], consentId: string) => {
  const index = consents.findIndex((c) => c.consentId === consentId);
  consents[index] = {
    ...consents[index]!,
    status: "withdrawn",
    endedAt: "2026-11-30T02:00:00Z",
  };
};

const problem = (status: number, detail: string, type = "about:blank") =>
  Response.json({ type, title: "Refused", status, detail }, { status });

// serveWithdrawals takes a respond callback for each withdrawal. The callback can change the consents that the API
// serves.
function serveWithdrawals(
  consents: ConsentSummary[],
  respond: (consentId: string) => Response = (consentId) => {
    withdraw(consents, consentId);
    return new Response(null, { status: 204 });
  },
) {
  serveSession();
  const requests: string[] = [];
  worker.use(
    http.get("/api/consents", ({ response }) => response(200).json({ consents })),
    http.post("/api/consents/{consentId}/withdrawal", ({ params }) => {
      requests.push(params.consentId);
      return respond(params.consentId);
    }),
  );
  return requests;
}

const dialog = () => page.getByRole("alertdialog");
const stopSharing = () => page.getByRole("main").getByRole("button", { name: "Stop sharing" });
const ended = () => page.getByRole("region", { name: "Ended consents" });

// Verifies: DR-1178
test("each current consent has the action to stop the sharing or to delete the data, and an ended consent has none", async () => {
  serveWithdrawals([
    { ...consent("c-1"), status: "waiting" },
    consent("c-2", { bankBrandId: "redgum", brandName: "Redgum Bank" }),
    consent("c-3", {
      bankBrandId: "harbour",
      brandName: "Harbour Bank",
      status: "needs_attention",
    }),
    consent("c-4", {
      bankBrandId: "kestrel",
      brandName: "Kestrel Bank",
      status: "withdrawn",
      endedAt: "2026-11-30T00:00:00Z",
    }),
    consent("c-5", { bankBrandId: "basalt", brandName: "Basalt Bank", status: "ended_by_bank" }),
  ]);

  renderApp("/data-sharing");

  const current = page.getByRole("region", { name: "Current consents" });
  await expect.element(current).toBeVisible();
  expect(current.getByRole("button", { name: "Stop sharing" }).elements()).toHaveLength(3);
  const basalt = current.getByRole("article", { name: "Basalt Bank" });
  expect(
    basalt
      .getByRole("button")
      .elements()
      .map((b) => b.textContent),
  ).toEqual(["Delete data"]);
  await expect.element(ended().getByRole("article", { name: "Kestrel Bank" })).toBeVisible();
  expect(ended().getByRole("button").query()).toBeNull();
});

// Verifies: DR-1179, DR-1180, DR-1181
test("the confirmation names the bank, gives the consequences, and says that the withdrawal cannot be reversed", async () => {
  serveWithdrawals([consent("c-1")]);

  renderApp("/data-sharing");
  await userEvent.click(stopSharing());

  await expect
    .element(dialog().getByRole("heading", { name: "Stop sharing your data from Wattle Bank?" }))
    .toBeVisible();
  const items = dialog().getByRole("listitem");
  expect(items.elements().map((item) => item.textContent)).toEqual([...withdrawalConsequences]);
  await expect.element(dialog().getByText("You cannot reverse this action.")).toBeVisible();
  await expect.element(dialog().getByRole("button", { name: "Cancel" })).toHaveFocus();
  // The irreversible confirmation applies the danger variant to its action (web/packages/ui, UI-0297).
  await expectNoAxeViolations(document.documentElement);
});

// Verifies: DR-1179
test("a cancel sends no withdrawal", async () => {
  const requests = serveWithdrawals([consent("c-1")]);

  renderApp("/data-sharing");
  await userEvent.click(stopSharing());
  await userEvent.click(dialog().getByRole("button", { name: "Cancel" }));

  await expect.element(dialog()).not.toBeInTheDocument();
  expect(requests).toEqual([]);
});

// Verifies: DR-1182, DR-1183
test("a withdrawal names the bank in a status message, and shows the consent in the ended group", async () => {
  const consents = [consent("c-1")];
  const requests = serveWithdrawals(consents);

  renderApp("/data-sharing");
  await userEvent.click(stopSharing());
  await userEvent.click(dialog().getByRole("button", { name: "Stop sharing" }));

  await expect.element(dialog()).not.toBeInTheDocument();
  await expect
    .element(page.getByRole("status").filter({ hasText: "You stopped" }))
    .toHaveTextContent("You stopped sharing your data from Wattle Bank.");
  await expect.element(page.getByRole("heading", { level: 1, name: "Data sharing" })).toHaveFocus();
  const withdrawn = ended().getByRole("article", { name: "Wattle Bank" });
  await expect.element(withdrawn).toBeVisible();
  // The status badge is beside the bank's name, and the end time has the term "Withdrawn" too.
  expect(withdrawn.element().querySelector(".connection-bank")?.textContent).toContain("Withdrawn");
  expect(page.getByRole("region", { name: "Current consents" }).query()).toBeNull();
  expect(requests).toEqual(["c-1"]);
});

// Verifies: DR-1256, DR-1180
test("the confirmation of a consent that the bank ended gives only the consequences of the deletion", async () => {
  serveWithdrawals([consent("c-1", { status: "ended_by_bank" })]);

  renderApp("/data-sharing");
  await userEvent.click(page.getByRole("main").getByRole("button", { name: "Delete data" }));

  await expect
    .element(dialog().getByRole("heading", { name: "Delete your data from Wattle Bank?" }))
    .toBeVisible();
  const items = dialog().getByRole("listitem");
  expect(items.elements().map((item) => item.textContent)).toEqual([...deletionConsequences]);
  await expect.element(dialog().getByText("You cannot reverse this action.")).toBeVisible();
  await expect.element(dialog().getByRole("button", { name: "Delete data" })).toBeVisible();
  await expectNoAxeViolations(document.documentElement);
});

// Verifies: DR-1182, DR-1183, DR-1247
test("a deletion names the bank in a status message, and shows the consent in the ended group", async () => {
  const consents = [consent("c-1", { status: "ended_by_bank" })];
  const requests = serveWithdrawals(consents);

  renderApp("/data-sharing");
  await userEvent.click(page.getByRole("main").getByRole("button", { name: "Delete data" }));
  await userEvent.click(dialog().getByRole("button", { name: "Delete data" }));

  await expect.element(dialog()).not.toBeInTheDocument();
  await expect
    .element(page.getByRole("status").filter({ hasText: "You deleted" }))
    .toHaveTextContent("You deleted your data from Wattle Bank.");
  await expect.element(ended().getByRole("article", { name: "Wattle Bank" })).toBeVisible();
  expect(requests).toEqual(["c-1"]);
});

// Verifies: DR-1184
test("a withdrawal of a consent that ended keeps the dialog, says that the consent changed, then shows the current state", async () => {
  const consents = [consent("c-1")];
  const requests = serveWithdrawals(consents, (consentId) => {
    withdraw(consents, consentId);
    return problem(409, "This consent changed. Look at your data sharing again.");
  });

  renderApp("/data-sharing");
  await userEvent.click(stopSharing());
  await userEvent.click(dialog().getByRole("button", { name: "Stop sharing" }));

  await expect
    .element(dialog().getByText("This consent changed. Look at your data sharing again."))
    .toBeVisible();
  await userEvent.click(dialog().getByRole("button", { name: "Cancel" }));

  await expect.element(dialog()).not.toBeInTheDocument();
  await expect.element(ended().getByRole("article", { name: "Wattle Bank" })).toBeVisible();
  expect(requests).toEqual(["c-1"]);
});

// Verifies: DR-1185
test("a withdrawal that fails keeps the dialog open with the error, and the app does not send it again", async () => {
  const requests = serveWithdrawals([consent("c-1")], () =>
    problem(500, "We could not stop the sharing. Try again in a few minutes."),
  );

  renderApp("/data-sharing");
  await userEvent.click(stopSharing());
  await userEvent.click(dialog().getByRole("button", { name: "Stop sharing" }));

  await expect
    .element(dialog().getByText("We could not stop the sharing. Try again in a few minutes."))
    .toBeVisible();
  await expect.element(dialog().getByRole("button", { name: "Stop sharing" })).toBeEnabled();
  expect(requests).toEqual(["c-1"]);
});

// Verifies: DR-1185
test("a withdrawal after the end of the session goes to the sign-in page, which says so", async () => {
  const sessionEnded = {
    type: sessionEndedType,
    title: "The session ended",
    status: 403,
    detail: "We signed you out. Sign in again.",
  } as const;
  serveWithdrawals([consent("c-1")], () => {
    worker.use(
      http.get("/api/session", ({ response }) => response(403).json(sessionEnded)),
      http.get("/api/consents", ({ response }) => response(403).json(sessionEnded)),
    );
    return Response.json(sessionEnded, { status: 403 });
  });

  renderApp("/data-sharing");
  await userEvent.click(stopSharing());
  await userEvent.click(dialog().getByRole("button", { name: "Stop sharing" }));
  await expect.element(dialog().getByText("We signed you out. Sign in again.")).toBeVisible();
  await userEvent.click(dialog().getByRole("button", { name: "Cancel" }));

  await expect.element(page.getByRole("heading", { level: 1, name: "Sign in" })).toBeVisible();
  await expect.element(page.getByText("We signed you out. Sign in again.")).toBeVisible();
});

// Verifies: DR-0217, DR-0218
describe.each(presets)("the withdrawal dialog of $name", (preset) => {
  test("passes the automated checks with no horizontal scroll at 320 CSS px", async () => {
    await page.viewport(narrowWidth, 900);
    serveWithdrawals([consent("c-1")]);

    await showPreset(preset, "/data-sharing");
    await userEvent.click(stopSharing());

    await expect.element(dialog()).toBeVisible();
    expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(narrowWidth);
    await expectNoAxeViolations(document.documentElement);
  });
});
