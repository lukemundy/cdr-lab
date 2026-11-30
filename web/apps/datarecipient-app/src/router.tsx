import {
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  type RouterHistory,
} from "@tanstack/react-router";

import { AccountPage } from "./AccountPage";
import { BankSelectionPage } from "./BankSelectionPage";
import { CallbackPage } from "./CallbackPage";
import { DataSharingPage } from "./DataSharingPage";
import { ConsentPage } from "./ConsentPage";
import { HomePage } from "./HomePage";
import { LandingPage } from "./LandingPage";
import { MemberDetailsPage } from "./MemberDetailsPage";
import { NewPasswordPage } from "./NewPasswordPage";
import { NoticePage } from "./NoticePage";
import { NotFoundPage } from "./NotFoundPage";
import { RecordsPage } from "./RecordsPage";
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

// A search value that is not one string is no value.
const stringOf = (value: unknown) => (typeof value === "string" ? value : undefined);

const homeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/home",
  validateSearch: (search: Record<string, unknown>): { connected?: string | undefined } => ({
    connected: stringOf(search.connected),
  }),
  component: function Home() {
    const { connected } = homeRoute.useSearch();
    return (
      <SignedIn>
        <HomePage connected={connected} />
      </SignedIn>
    );
  },
});

const dataSharingRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/data-sharing",
  component: () => (
    <SignedIn>
      <DataSharingPage />
    </SignedIn>
  ),
});

const recordsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/data-sharing/records",
  component: () => (
    <SignedIn>
      <RecordsPage />
    </SignedIn>
  ),
});

// A page number that is not a whole number of 1 or more is the first page.
function pageOf(value: unknown): number | undefined {
  const page = typeof value === "string" || typeof value === "number" ? Number(value) : Number.NaN;
  return Number.isInteger(page) && page >= 1 ? page : undefined;
}

const accountRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/accounts/$accountId",
  validateSearch: (search: Record<string, unknown>): { page?: number | undefined } => ({
    page: pageOf(search.page),
  }),
  component: function Account() {
    const { accountId } = accountRoute.useParams();
    const { page = 1 } = accountRoute.useSearch();
    return (
      <SignedIn>
        <AccountPage key={accountId} accountId={accountId} page={page} />
      </SignedIn>
    );
  },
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

const consentRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/connect/$bankBrandId",
  validateSearch: (search: Record<string, unknown>): { replaces?: string | undefined } => ({
    replaces: stringOf(search.replaces),
  }),
  component: function Consent() {
    const { bankBrandId } = consentRoute.useParams();
    const { replaces } = consentRoute.useSearch();
    return (
      <SignedIn>
        <ConsentPage bankBrandId={bankBrandId} replaces={replaces} />
      </SignedIn>
    );
  },
});

const noticeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/connect/$bankBrandId/notice/$consentId",
  component: function Notice() {
    const { bankBrandId, consentId } = noticeRoute.useParams();
    return (
      <SignedIn>
        <NoticePage bankBrandId={bankBrandId} consentId={consentId} />
      </SignedIn>
    );
  },
});

// The redirect URI of the software product (services/datarecipient/design/participation.md, DR-0702).
const callbackRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/connect/callback",
  validateSearch: (search: Record<string, unknown>): { response?: string | undefined } => ({
    response: stringOf(search.response),
  }),
  component: function Callback() {
    const { response } = callbackRoute.useSearch();
    return (
      <SignedIn>
        <CallbackPage response={response} />
      </SignedIn>
    );
  },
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
  dataSharingRoute,
  recordsRoute,
  accountRoute,
  bankSelectionRoute,
  consentRoute,
  noticeRoute,
  callbackRoute,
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
