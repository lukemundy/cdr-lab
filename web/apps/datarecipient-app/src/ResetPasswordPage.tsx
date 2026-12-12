import { Form, type FormRefusal } from "@cdr-lab/ui/form";
import { TextField } from "@cdr-lab/ui/form-field";
import { Link as TextLink } from "@cdr-lab/ui/link";
import { textOf } from "@cdr-lab/web-platform/form-values";
import { refusalOf } from "@cdr-lab/web-platform/problem";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { AccessLayout } from "./access";
import { requestPasswordReset } from "./api/client";
import { usePageTitle } from "./brand";

// The request asks for the email address only, and its page is the same for every address
// (services/datarecipient/design/sign-in.md, DR-0440 and DR-0441).
export function ResetPasswordPage() {
  usePageTitle("Reset your password");
  const [sent, setSent] = useState(false);

  async function submit(data: FormData): Promise<FormRefusal | undefined> {
    try {
      await requestPasswordReset(textOf(data, "email"));
    } catch (error) {
      return refusalOf(error);
    }
    setSent(true);
    return undefined;
  }

  if (sent) {
    return (
      <AccessLayout>
        <h1>Check your email</h1>
        <p>
          If a member has this email address, we sent an email with a link to it. The link is valid
          for 30 minutes.
        </p>
        <p>
          If you do not get the email, check your spam folder, or{" "}
          <TextLink
            render={(props) => <button {...props} type="button" onClick={() => setSent(false)} />}
          >
            ask again
          </TextLink>
          .
        </p>
      </AccessLayout>
    );
  }

  return (
    <AccessLayout>
      <h1>Reset your password</h1>
      <p>Enter the email address of your membership. We send you an email with a link.</p>
      <Form
        label="Reset your password"
        submitLabel="Send the link"
        cancel={<Link to="/sign-in" />}
        onSubmit={submit}
      >
        <TextField
          label="Email address"
          name="email"
          type="email"
          autoComplete="username"
          autoCapitalize="none"
          spellCheck={false}
          description="For example, name@example.test"
        />
      </Form>
    </AccessLayout>
  );
}
