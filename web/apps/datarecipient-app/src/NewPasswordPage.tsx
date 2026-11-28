import { Alert } from "@cdr-lab/ui/alert";
import { Form, type FormRefusal } from "@cdr-lab/ui/form";
import { PasswordField } from "@cdr-lab/ui/form-field";
import { Link as TextLink } from "@cdr-lab/ui/link";
import { textOf } from "@cdr-lab/web-platform/form-values";
import { ProblemError, refusalOf } from "@cdr-lab/web-platform/problem";
import { useQueryClient } from "@tanstack/react-query";
import { Link, useLocation, useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { AccessLayout } from "./access";
import { resetPassword } from "./api/client";
import { usePageTitle } from "./brand";
import { sessionKey } from "./session";

// The token is in the fragment of the reset link, which the browser does not send to the server
// (services/datarecipient/design/sign-in.md, DR-0444). The page sends no request before the submit.
export function NewPasswordPage() {
  usePageTitle("Choose a new password");
  const hash = useLocation({ select: (location) => location.hash });
  const [token] = useState(() => new URLSearchParams(hash).get("token") ?? "");
  const [broken, setBroken] = useState(token === "");
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  // The address bar and the history then have no token.
  useEffect(() => {
    if (hash !== "") void navigate({ to: "/new-password", hash: "", replace: true });
  }, [hash, navigate]);

  async function submit(data: FormData): Promise<FormRefusal | undefined> {
    try {
      await resetPassword(token, textOf(data, "password"));
    } catch (error) {
      if (error instanceof ProblemError && error.status === 410) {
        setBroken(true);
        return undefined;
      }
      return refusalOf(error);
    }
    // The reset ended each session of the member, also a session of this browser.
    queryClient.removeQueries({ queryKey: sessionKey });
    await navigate({ to: "/sign-in", state: (state) => ({ ...state, passwordChanged: true }) });
    return undefined;
  }

  if (broken) {
    return (
      <AccessLayout>
        <h1>This link does not work</h1>
        <Alert title="The link is not valid, it has expired or it was used.">
          A link is valid for 30 minutes, and you can use it one time. A new request makes each
          earlier link stop working.
        </Alert>
        <p>
          <TextLink render={<Link to="/reset-password" />}>Ask for a new link</TextLink>.
        </p>
      </AccessLayout>
    );
  }

  return (
    <AccessLayout>
      <h1>Choose a new password</h1>
      <p>
        After the change, we sign you out on each device. Then you sign in with the new password.
      </p>
      <Form
        label="Choose a new password"
        submitLabel="Change password"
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
