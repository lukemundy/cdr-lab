import { Form, type FormRefusal } from "@cdr-lab/ui/form";
import { PasswordField, TextField } from "@cdr-lab/ui/form-field";
import { Link as TextLink } from "@cdr-lab/ui/link";
import { textOf } from "@cdr-lab/web-platform/form-values";
import { refusalOf } from "@cdr-lab/web-platform/problem";
import { useQueryClient } from "@tanstack/react-query";
import { type HistoryState, Link, useLocation, useNavigate } from "@tanstack/react-router";

import { AccessLayout } from "./access";
import { signIn } from "./api/client";
import { usePageTitle } from "./brand";
import {
  clearSessionEnded,
  isSessionEnded,
  memberDetailsKey,
  sessionKey,
  useSession,
  useSessionEndedRecord,
} from "./session";

declare module "@tanstack/react-router" {
  interface HistoryState {
    // The sign-in page shows that the password changed (services/datarecipient/design/sign-in.md, DR-0448).
    passwordChanged?: boolean;
  }
}

function noticeOf(state: HistoryState): string | undefined {
  if (state.passwordChanged === true)
    return "Your password changed. Sign in with your new password.";
  if (state.verified === true)
    return "Your email address is verified, and your membership is ready.";
  return undefined;
}

// services/datarecipient/design/sign-in.md, DR-0400 to DR-0409 and DR-0413.
export function SignInPage() {
  usePageTitle("Sign in");
  const notice = useLocation({ select: (location) => noticeOf(location.state) });
  const session = useSession();
  const endedRecord = useSessionEndedRecord();
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  async function submit(data: FormData): Promise<FormRefusal | undefined> {
    try {
      await signIn(textOf(data, "email"), textOf(data, "password"));
    } catch (error) {
      return refusalOf(error);
    }
    clearSessionEnded(queryClient);
    // The details of a member who signed in before in this browser are not the details of this member.
    queryClient.removeQueries({ queryKey: memberDetailsKey });
    await queryClient.invalidateQueries({ queryKey: sessionKey });
    await navigate({ to: "/home" });
    return undefined;
  }

  return (
    <AccessLayout>
      <h1>Sign in</h1>
      {notice !== undefined && <output className="app-notice">{notice}</output>}
      {notice === undefined && (endedRecord || isSessionEnded(session.error)) && (
        <output className="app-notice">We signed you out. Sign in again.</output>
      )}
      <Form label="Sign in" submitLabel="Sign in" cancel={<Link to="/" />} onSubmit={submit}>
        <TextField
          label="Email address"
          name="email"
          type="email"
          autoComplete="username"
          autoCapitalize="none"
          spellCheck={false}
        />
        <PasswordField label="Password" name="password" autoComplete="current-password" />
      </Form>
      <p>
        <TextLink render={<Link to="/reset-password" />}>Forgot your password?</TextLink>
      </p>
      <p>
        Not a member? <TextLink render={<Link to="/sign-up" />}>Sign up</TextLink>
      </p>
    </AccessLayout>
  );
}
