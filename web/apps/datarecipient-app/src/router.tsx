import {
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  type RouterHistory,
} from "@tanstack/react-router";

import { BankSelectionPage } from "./BankSelectionPage";
import { HomePage } from "./HomePage";
import { LandingPage } from "./LandingPage";
import { MemberDetailsPage } from "./MemberDetailsPage";
import { NewPasswordPage } from "./NewPasswordPage";
import { NotFoundPage } from "./NotFoundPage";
import { CdrPolicyPage, PrivacyPolicyPage } from "./policies";
import { ResetPasswordPage } from "./ResetPasswordPage";
import { SignedIn } from "./session";
import { Shell } from "./shell";
import { SignInPage } from "./SignInPage";
import { CheckEmailPage, SignUpPage } from "./SignUpPage";
import { VerifyEmailPage } from "./VerifyEmailPage";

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

const signUpRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/sign-up",
  component: SignUpPage,
});

const checkEmailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/sign-up/check-email",
  component: CheckEmailPage,
});

const verifyEmailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/verify-email",
  component: VerifyEmailPage,
});

const signInRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/sign-in",
  component: SignInPage,
});

const resetPasswordRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/reset-password",
  component: ResetPasswordPage,
});

const newPasswordRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/new-password",
  component: NewPasswordPage,
});

const homeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/home",
  component: () => (
    <SignedIn>
      <HomePage />
    </SignedIn>
  ),
});

const bankSelectionRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/connect",
  component: () => (
    <SignedIn>
      <BankSelectionPage />
    </SignedIn>
  ),
});

const memberDetailsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/member-details",
  component: () => (
    <SignedIn needsDetails={false}>
      <MemberDetailsPage />
    </SignedIn>
  ),
});

const routeTree = rootRoute.addChildren([
  landingRoute,
  privacyPolicyRoute,
  cdrPolicyRoute,
  signUpRoute,
  checkEmailRoute,
  verifyEmailRoute,
  signInRoute,
  resetPasswordRoute,
  newPasswordRoute,
  homeRoute,
  bankSelectionRoute,
  memberDetailsRoute,
]);

export function createAppRouter(history?: RouterHistory) {
  return createRouter({ routeTree, ...(history && { history }) });
}

declare module "@tanstack/react-router" {
  interface Register {
    router: ReturnType<typeof createAppRouter>;
  }
}
