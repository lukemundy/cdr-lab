import { render } from "@cdr-lab/ui/test/render";
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from "@tanstack/react-router";
import { expect, test } from "vitest";
import { page } from "vitest/browser";

import { PageHeading } from "./page-heading";

function renderPage() {
  const rootRoute = createRootRoute();
  const route = createRoute({
    getParentRoute: () => rootRoute,
    path: "/",
    component: () => <PageHeading>Data sharing</PageHeading>,
  });
  const router = createRouter({
    routeTree: rootRoute.addChildren([route]),
    history: createMemoryHistory({ initialEntries: ["/"] }),
  });
  render(<RouterProvider router={router} />);
  return router;
}

const heading = () => page.getByRole("heading", { level: 1, name: "Data sharing" });

// Verifies: WCON-0029
test("the heading shows no status message and does not take the focus when no action went to the page", async () => {
  renderPage();

  await expect.element(heading()).toBeVisible();
  await expect.element(heading()).not.toHaveFocus();
  expect(page.getByRole("status").query()).toBeNull();
});

// Verifies: WCON-0029
test("after an action goes to the page, the heading takes the focus and a status message gives the result", async () => {
  const router = renderPage();
  await expect.element(heading()).toBeVisible();

  await router.navigate({ to: "/", state: { status: "You stopped the sharing." } });

  await expect.element(page.getByRole("status")).toHaveTextContent("You stopped the sharing.");
  await expect.element(heading()).toHaveFocus();
});
