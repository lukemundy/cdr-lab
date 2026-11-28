import { Alert } from "@cdr-lab/ui/alert";
import { Form, type FormRefusal } from "@cdr-lab/ui/form";
import { PasswordField } from "@cdr-lab/ui/form-field";
import { Link as TextLink } from "@cdr-lab/ui/link";
import { textOf } from "@cdr-lab/web-platform/form-values";
import { ProblemError, refusalOf } from "@cdr-lab/web-platform/problem";
import { Link, useLocation, useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { AccessLayout } from "./access";
import { verifySignUp } from "./api/client";
import { useBrand, usePageTitle } from "./brand";

declare module "@tanstack/react-router" {
  interface HistoryState {
    // The sign-in page shows that the email address is verified (services/datarecipient/design/sign-up.md, DR-0336).
    verified?: boolean;
  }
}

// The token is in the fragment of the link, which the browser does not send to the server
// (services/datarecipient/design/sign-up.md, DR-0330 and DR-0333). The page sends no request before the submit.
export function VerifyEmailPage() {
  usePageTitle("Set your password");
  const { name } = useBrand();
  const hash = useLocation({ select: (location) => location.hash });
  const [token] = useState(() => new URLSearchParams(hash).get("token") ?? "");
  const [broken, setBroken] = useState(token === "");
  const navigate = useNavigate();

  // The address bar and the history then have no token.
  useEffect(() => {
    if (hash !== "") void navigate({ to: "/verify-email", hash: "", replace: true });
  }, [hash, navigate]);

  async function submit(data: FormData): Promise<FormRefusal | undefined> {
    try {
      await verifySignUp(token, textOf(data, "password"));
    } catch (error) {
      if (error instanceof ProblemError && error.status === 410) {
        setBroken(true);
        return undefined;
      }
      return refusalOf(error);
    }
    await navigate({ to: "/sign-in", state: (state) => ({ ...state, verified: true }) });
    return undefined;
  }

  if (broken) {
    return (
      <AccessLayout>
        <h1>This link does not work</h1>
        <Alert title="The link is not valid, it has expired or it was used.">
          A link is valid for 24 hours, and you can use it one time.
        </Alert>
        <p>
          <TextLink render={<Link to="/sign-up" />}>Sign up again</TextLink> to get a new link, or{" "}
          <TextLink render={<Link to="/sign-in" />}>sign in</TextLink> if you are a member.
        </p>
      </AccessLayout>
    );
  }

  return (
    <AccessLayout>
      <h1>Set your password</h1>
      <p>Your password confirms your email address and makes your {name} membership.</p>
      <Form
        label="Set your password"
        submitLabel="Set password"
        cancel={<Link to="/" />}
        onSubmit={submit}
      >
        <PasswordField
          label="New password"
          name="password"
          autoComplete="new-password"
          description="Use 15 characters or more. A phrase of some words is easy to remember. Do not use a common password, your email address or the name of the app."
        />
      </Form>
    </AccessLayout>
  );
}
