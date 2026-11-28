import {
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  type RouterHistory,
} from "@tanstack/react-router";

import { LandingPage } from "./LandingPage";
import { NotFoundPage } from "./NotFoundPage";
import { CdrPolicyPage, PrivacyPolicyPage } from "./policies";
import { Shell } from "./shell";

// The pages of the web app (services/datarecipient/design/web-app.md) are routes below the root.
const rootRoute = createRootRoute({
  component: () => (
    <Shell>
      <Outlet />
    </Shell>
  ),
  notFoundComponent: NotFoundPage,
});

const landingRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: LandingPage,
});

const privacyPolicyRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/privacy-policy",
  component: PrivacyPolicyPage,
});

const cdrPolicyRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/cdr-policy",
  component: CdrPolicyPage,
});

const routeTree = rootRoute.addChildren([landingRoute, privacyPolicyRoute, cdrPolicyRoute]);

export function createAppRouter(history?: RouterHistory) {
  return createRouter({ routeTree, ...(history && { history }) });
}

declare module "@tanstack/react-router" {
  interface Register {
    router: ReturnType<typeof createAppRouter>;
  }
}
