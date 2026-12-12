import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { sessionEndedType } from "./api/client";
import { http, renderApp, serveSession, worker } from "./test/app";

const notSignedIn =
  "We could not sign you in. Check your email address and password. If you signed up, confirm your email address first.";

// Verifies: DR-0400, DR-0401, DR-0402, DR-0408
test("the sign-in page asks for the email address and the password, with a link to the reset", async () => {
  renderApp("/sign-in");

  const email = page.getByRole("textbox", { name: "Email address" });
  await expect.element(email).toHaveAttribute("autocomplete", "username");
  const password = page.getByLabelText("Password", { exact: true });
  await expect.element(password).toHaveAttribute("type", "password");
  await expect.element(password).toHaveAttribute("autocomplete", "current-password");
  await expect.element(page.getByRole("button", { name: /show password/i })).toBeVisible();
  expect(email.element().getAttribute("onpaste")).toBeNull();
  expect(password.element().getAttribute("onpaste")).toBeNull();
  await expect
    .element(page.getByRole("link", { name: "Forgot your password?" }))
    .toHaveAttribute("href", "/reset-password");
});

// Verifies: DR-0404, DR-0409, DR-0221
test("a sign-in sends the address and the password, and shows the home page with the sign-out control", async () => {
  let body: unknown;
  worker.use(
    http.post("/api/session", async ({ request, response }) => {
      body = await request.json();
      serveSession();
      return response(204).empty();
    }),
  );
  const router = renderApp("/sign-in");

  await userEvent.fill(page.getByRole("textbox", { name: "Email address" }), "name@example.test");
  await userEvent.fill(page.getByLabelText("Password", { exact: true }), "a quiet orange kayak");
  await userEvent.click(page.getByRole("button", { name: "Sign in" }));

  await expect.element(page.getByRole("heading", { level: 1, name: "Your banks" })).toBeVisible();
  expect(body).toEqual({ email: "name@example.test", password: "a quiet orange kayak" });
  expect(router.state.location.pathname).toBe("/home");
  const header = page.getByRole("banner");
  await expect.element(header.getByRole("link", { name: "Home" })).toHaveAttribute("href", "/home");
  await expect
    .element(header.getByRole("link", { name: "Your details" }))
    .toHaveAttribute("href", "/member-details");
  await expect.element(header.getByRole("button", { name: "Sign out" })).toBeVisible();
});

// Verifies: DR-0405
test("a refused sign-in shows the one refusal of the data recipient", async () => {
  worker.use(
    http.post("/api/session", ({ response }) =>
      response(400).json({
        type: "about:blank",
        title: "Bad Request",
        status: 400,
        detail: notSignedIn,
      }),
    ),
  );
  renderApp("/sign-in");

  await userEvent.fill(page.getByRole("textbox", { name: "Email address" }), "name@example.test");
  await userEvent.fill(page.getByLabelText("Password", { exact: true }), "an incorrect password");
  await userEvent.click(page.getByRole("button", { name: "Sign in" }));

  await expect.element(page.getByText(notSignedIn)).toBeVisible();
});

// Verifies: DR-0410
test("a sign-out shows the landing page and the sign-in link", async () => {
  serveSession();
  worker.use(
    http.delete("/api/session", ({ response }) => {
      worker.resetHandlers();
      return response(204).empty();
    }),
  );
  const router = renderApp("/home");

  await userEvent.click(page.getByRole("banner").getByRole("button", { name: "Sign out" }));

  await expect
    .element(
      page.getByRole("heading", { level: 1, name: "See all your bank accounts in one place." }),
    )
    .toBeVisible();
  expect(router.state.location.pathname).toBe("/");
  await expect
    .element(page.getByRole("banner").getByRole("link", { name: "Sign in" }))
    .toBeVisible();
});

// Verifies: DR-0412
test("the home page with no session shows the sign-in page", async () => {
  const router = renderApp("/home");

  await expect.element(page.getByRole("heading", { level: 1, name: "Sign in" })).toBeVisible();
  expect(router.state.location.pathname).toBe("/sign-in");
});

// Verifies: DR-0413
test("the home page after the session ended shows the sign-in page that says that the member was signed out", async () => {
  worker.use(
    http.get("/api/session", ({ response }) =>
      response(403).json({
        type: sessionEndedType,
        title: "The session ended",
        status: 403,
        detail: "We signed you out. Sign in again.",
      }),
    ),
  );
  renderApp("/home");

  await expect.element(page.getByText("We signed you out. Sign in again.")).toBeVisible();
});

// Verifies: DR-1100, DR-0215
test("the home page says that the member has no connected bank", async () => {
  serveSession();
  renderApp("/home");

  await expect.element(page.getByText("You haven't connected a bank yet.")).toBeVisible();
});

// Verifies: DR-0440, DR-0441
test("a reset request asks only for the address and shows the same page for each address", async () => {
  let body: unknown;
  worker.use(
    http.post("/api/password-resets", async ({ request, response }) => {
      body = await request.json();
      return response(202).empty();
    }),
  );
  renderApp("/reset-password");

  const form = page.getByRole("form", { name: "Reset your password" });
  await expect.element(form).toBeVisible();
  expect(form.element().querySelectorAll("input")).toHaveLength(1);
  await userEvent.fill(page.getByRole("textbox", { name: "Email address" }), "name@example.test");
  await userEvent.click(page.getByRole("button", { name: "Send link" }));

  await expect
    .element(page.getByRole("heading", { level: 1, name: "Check your email" }))
    .toBeVisible();
  await expect.element(page.getByText(/^If this email address belongs to a member/)).toBeVisible();
  expect(body).toEqual({ email: "name@example.test" });
});

// Verifies: DR-0444, DR-0446, DR-0448
test("the page of a reset link sends the token of the fragment and then shows the sign-in page", async () => {
  let body: unknown;
  worker.use(
    http.post("/api/password-resets/confirmation", async ({ request, response }) => {
      body = await request.json();
      return response(204).empty();
    }),
  );
  const router = renderApp("/new-password#token=abc");

  await expect.poll(() => router.state.location.hash).toBe("");
  await userEvent.fill(page.getByLabelText("New password"), "a new password for the river");
  await userEvent.click(page.getByRole("button", { name: "Change password" }));

  await expect
    .element(page.getByText("Your password changed. Sign in with your new password."))
    .toBeVisible();
  expect(body).toEqual({ token: "abc", password: "a new password for the river" });
  expect(router.state.location.pathname).toBe("/sign-in");
});

// Verifies: DR-0449
test("a reset link that does not work says so and links to a new request", async () => {
  worker.use(
    http.post("/api/password-resets/confirmation", ({ response }) =>
      response(410).json({
        type: "about:blank",
        title: "Gone",
        status: 410,
        detail: "This link does not work.",
      }),
    ),
  );
  renderApp("/new-password#token=abc");

  await userEvent.fill(page.getByLabelText("New password"), "a new password for the river");
  await userEvent.click(page.getByRole("button", { name: "Change password" }));

  await expect
    .element(page.getByRole("heading", { level: 1, name: "This link does not work" }))
    .toBeVisible();
  await expect
    .element(page.getByRole("link", { name: "Ask for a new link" }))
    .toHaveAttribute("href", "/reset-password");
});

// Verifies: DR-0445, DR-0449
test("a second reset link in the same tab shows the form again after a link that does not work", async () => {
  const tokens: unknown[] = [];
  worker.use(
    http.post("/api/password-resets/confirmation", async ({ request, response }) => {
      const body = await request.json();
      tokens.push(body.token);
      return body.token === "old"
        ? response(410).json({ type: "about:blank", title: "Gone", status: 410, detail: "No." })
        : response(204).empty();
    }),
  );
  const router = renderApp("/new-password#token=old");

  await userEvent.fill(page.getByLabelText("New password"), "a new password for the river");
  await userEvent.click(page.getByRole("button", { name: "Change password" }));
  await expect
    .element(page.getByRole("heading", { level: 1, name: "This link does not work" }))
    .toBeVisible();

  await router.navigate({ to: "/new-password", hash: "token=new" });

  await userEvent.fill(page.getByLabelText("New password"), "a new password for the river");
  await userEvent.click(page.getByRole("button", { name: "Change password" }));
  await expect
    .element(page.getByText("Your password changed. Sign in with your new password."))
    .toBeVisible();
  expect(tokens).toEqual(["old", "new"]);
});
