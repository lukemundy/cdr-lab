import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { http, renderApp, serveBrand, wideWidth, worker } from "./test/app";

const fieldErrorsType =
  "https://github.com/lukemundy/cdr-lab/blob/main/pkg/platform/problem/DESIGN.md#prob-0002" as const;

const box = (selector: string) =>
  document.querySelector(selector)?.getBoundingClientRect() ?? new DOMRect();

// Verifies: DR-0300, DR-0301, DR-0303, DR-0304
test("the sign-up page asks only for the email address, with an example on the domain .test", async () => {
  renderApp("/sign-up");

  const field = page.getByRole("textbox", { name: "Email address" });
  await expect.element(field).toHaveAttribute("type", "email");
  await expect.element(field).toHaveAttribute("autocomplete", "email");
  await expect.element(field).toHaveAccessibleDescription("For example, name@example.test");
  const form = page.getByRole("form", { name: "Sign up" });
  expect(form.element().querySelectorAll("input")).toHaveLength(1);
  expect(field.element().getAttribute("onpaste")).toBeNull();
});

// Verifies: DR-0229
test("the sign-up page has the access photo above the form on a phone and next to it on a wide screen", async () => {
  serveBrand({ brandName: "Fernleaf", photos: ["access.webp"], contactEmail: "cdr@fernleaf.test" });
  renderApp("/sign-up");

  await expect
    .poll(() => document.querySelector("main img.access-photo")?.getAttribute("src"))
    .toBe("/brand/access.webp");
  expect(box(".access-content").top).toBeGreaterThanOrEqual(box(".access-photo").bottom);

  await page.viewport(wideWidth, 900);

  await expect
    .poll(() => box(".access-content").left)
    .toBeGreaterThanOrEqual(box(".access-photo").right);
});

// Verifies: DR-0307
test("a sign-up sends the address and shows the page that asks the consumer to check their email", async () => {
  let body: unknown;
  worker.use(
    http.post("/api/sign-ups", async ({ request, response }) => {
      body = await request.json();
      return response(202).empty();
    }),
  );
  const router = renderApp("/sign-up");

  await userEvent.fill(page.getByRole("textbox", { name: "Email address" }), "name@example.test");
  await userEvent.click(page.getByRole("button", { name: "Continue" }));

  await expect
    .element(page.getByRole("heading", { level: 1, name: "Check your email" }))
    .toBeVisible();
  expect(body).toEqual({ email: "name@example.test" });
  expect(router.state.location.pathname).toBe("/sign-up/check-email");
});

// Verifies: DR-0344
test("a refused address shows the error at its field and in the error summary", async () => {
  worker.use(
    http.post("/api/sign-ups", ({ response }) =>
      response(400).json({
        type: fieldErrorsType,
        title: "Values in the request are not valid",
        status: 400,
        detail: "One or more values in the request are not valid.",
        errors: [
          { pointer: "#/email", detail: "Enter an email address in the format name@example.test" },
        ],
      }),
    ),
  );
  renderApp("/sign-up");

  await userEvent.fill(page.getByRole("textbox", { name: "Email address" }), "name");
  await userEvent.click(page.getByRole("button", { name: "Continue" }));

  const field = page.getByRole("textbox", { name: "Email address" });
  await expect.element(field).toHaveAttribute("aria-invalid", "true");
  await expect
    .element(
      page.getByRole("link", { name: "Enter an email address in the format name@example.test" }),
    )
    .toBeVisible();
});

// Verifies: DR-0302, DR-0330, DR-0333
test("the page of the link asks for a new password, removes the token from the URL and sends nothing before the submit", async () => {
  let requests = 0;
  worker.use(
    http.post("/api/sign-ups/verification", ({ response }) => {
      requests++;
      return response(204).empty();
    }),
  );
  const router = renderApp("/verify-email#token=abc");

  const field = page.getByLabelText("New password");
  await expect.element(field).toHaveAttribute("type", "password");
  await expect.element(field).toHaveAttribute("autocomplete", "new-password");
  await expect.element(page.getByRole("button", { name: "Show password" })).toBeVisible();
  await expect.poll(() => router.state.location.hash).toBe("");
  expect(requests).toBe(0);
});

// Verifies: DR-0334, DR-0336
test("a valid link with a password shows the sign-in page with the verified message", async () => {
  let body: unknown;
  worker.use(
    http.post("/api/sign-ups/verification", async ({ request, response }) => {
      body = await request.json();
      return response(204).empty();
    }),
  );
  const router = renderApp("/verify-email#token=abc");

  await userEvent.fill(page.getByLabelText("New password"), "correct horse battery staple");
  await userEvent.click(page.getByRole("button", { name: "Set password" }));

  const message = page.getByText("Your email address is verified, and your membership is ready.");
  await expect.element(message).toBeVisible();
  expect(message.element().tagName).toBe("OUTPUT");
  expect(router.state.location.pathname).toBe("/sign-in");
  expect(body).toEqual({ token: "abc", password: "correct horse battery staple" });
});

// Verifies: DR-0317
test("a refused password shows the reason at the field", async () => {
  const detail = "This password is too common. Choose a different password";
  worker.use(
    http.post("/api/sign-ups/verification", ({ response }) =>
      response(400).json({
        type: fieldErrorsType,
        title: "Values in the request are not valid",
        status: 400,
        detail: "One or more values in the request are not valid.",
        errors: [{ pointer: "#/password", detail }],
      }),
    ),
  );
  renderApp("/verify-email#token=abc");

  await userEvent.fill(page.getByLabelText("New password"), "123456789987654321");
  await userEvent.click(page.getByRole("button", { name: "Set password" }));

  await expect.element(page.getByLabelText("New password")).toHaveAttribute("aria-invalid", "true");
  await expect.element(page.getByRole("link", { name: detail })).toBeVisible();
});

// Verifies: DR-0337
test("a link that does not work says so, with a way to sign up again or sign in", async () => {
  worker.use(
    http.post("/api/sign-ups/verification", ({ response }) =>
      response(410).json({
        type: "about:blank",
        title: "Gone",
        status: 410,
        detail: "This link does not work.",
      }),
    ),
  );
  renderApp("/verify-email#token=abc");

  await userEvent.fill(page.getByLabelText("New password"), "correct horse battery staple");
  await userEvent.click(page.getByRole("button", { name: "Set password" }));

  await expect
    .element(page.getByRole("heading", { level: 1, name: "This link does not work" }))
    .toBeVisible();
  await expect
    .element(page.getByRole("link", { name: "Sign up again" }))
    .toHaveAttribute("href", "/sign-up");
  await expect
    .element(page.getByRole("main").getByRole("link", { name: "sign in" }))
    .toHaveAttribute("href", "/sign-in");
});
