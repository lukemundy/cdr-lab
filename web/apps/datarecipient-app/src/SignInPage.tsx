import { useLocation } from "@tanstack/react-router";

import { AccessLayout } from "./access";
import { usePageTitle } from "./brand";

// The sign-in form comes with the sign-in of a member (services/datarecipient/design/sign-in.md). Until then, the
// page shows that the email address is verified (services/datarecipient/design/sign-up.md, DR-0336).
export function SignInPage() {
  usePageTitle("Sign in");
  const verified = useLocation({ select: (location) => location.state.verified === true });

  return (
    <AccessLayout>
      <h1>Sign in</h1>
      {verified && (
        <output className="app-notice">
          Your email address is verified, and your membership is ready.
        </output>
      )}
      <p>The sign-in is not available yet.</p>
    </AccessLayout>
  );
}
