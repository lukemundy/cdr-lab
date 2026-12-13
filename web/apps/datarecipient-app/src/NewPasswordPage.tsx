import { Alert } from "@cdr-lab/ui/alert";
import { Form, type FormRefusal } from "@cdr-lab/ui/form";
import { PasswordField } from "@cdr-lab/ui/form-field";
import { Link as TextLink } from "@cdr-lab/ui/link";
import { textOf } from "@cdr-lab/web-platform/form-values";
import { ProblemError, refusalOf } from "@cdr-lab/web-platform/problem";
import { useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";

import { AccessLayout } from "./access";
import { resetPassword } from "./api/client";
import { usePageTitle } from "./brand";
import { useLinkToken } from "./link-token";
import { sessionKey } from "./session";

// The token is in the reset link's fragment, which the browser does not send to the server
// (services/datarecipient/design/sign-in.md, DR-0444). The page sends no request before the submit.
export function NewPasswordPage() {
  usePageTitle("Choose a new password");
  const { token, broken, setBroken } = useLinkToken("/new-password");
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  async function submit(data: FormData): Promise<FormRefusal | undefined> {
    try {
      await resetPassword(token, textOf(data, "password"));
    } catch (error) {
      if (error instanceof ProblemError && error.status === 410) {
        setBroken();
        return undefined;
      }
      return refusalOf(error);
    }
    // The reset ended all of the member's sessions, including this browser's.
    queryClient.removeQueries({ queryKey: sessionKey });
    await navigate({ to: "/sign-in", state: (state) => ({ ...state, passwordChanged: true }) });
    return undefined;
  }

  if (broken) {
    return (
      <AccessLayout>
        <h1>This link does not work</h1>
        <Alert title="The link isn't valid, has expired or was already used.">
          A link works for 30 minutes and you can use it once. Each new request cancels earlier
          links.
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
        When you change your password, we sign you out on every device. Then you can sign in with
        the new one.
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
          description="Use at least 15 characters. A phrase of a few words is easy to remember. Avoid common passwords, your email address and the app's name."
        />
      </Form>
    </AccessLayout>
  );
}
