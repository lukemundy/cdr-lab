import { Form, type FormRefusal } from "@cdr-lab/ui/form";
import { TextField } from "@cdr-lab/ui/form-field";
import { Link as TextLink } from "@cdr-lab/ui/link";
import { textOf } from "@cdr-lab/web-platform/form-values";
import { refusalOf } from "@cdr-lab/web-platform/problem";
import { Link, useNavigate } from "@tanstack/react-router";

import { AccessLayout } from "./access";
import { signUp } from "./api/client";
import { useBrand, usePageTitle } from "./brand";

// The sign-up asks for the email address only. The consumer sets the password on the link's page
// (services/datarecipient/design/sign-up.md, DR-0300).
export function SignUpPage() {
  usePageTitle("Sign up");
  const { name } = useBrand();
  const navigate = useNavigate();

  async function submit(data: FormData): Promise<FormRefusal | undefined> {
    try {
      await signUp(textOf(data, "email"));
    } catch (error) {
      return refusalOf(error);
    }
    await navigate({ to: "/sign-up/check-email" });
    return undefined;
  }

  return (
    <AccessLayout>
      <h1>Sign up</h1>
      <p>
        To become a member of {name}, enter your email address. We send you an email with a link. On
        the page of the link, you set your password.
      </p>
      <Form label="Sign up" submitLabel="Continue" cancel={<Link to="/" />} onSubmit={submit}>
        <TextField
          label="Email address"
          name="email"
          type="email"
          autoComplete="email"
          autoCapitalize="none"
          spellCheck={false}
          description="For example, name@example.test"
        />
      </Form>
      <p>
        Already a member? <TextLink render={<Link to="/sign-in" />}>Sign in</TextLink>
      </p>
    </AccessLayout>
  );
}

// The page is the same for every address, so it does not reveal whether the address has a member (DR-0307).
export function CheckEmailPage() {
  usePageTitle("Check your email");

  return (
    <AccessLayout>
      <h1>Check your email</h1>
      <p>We sent an email to the address that you gave. Follow the instructions in the email.</p>
      <p>
        A link in the email is valid for 24 hours. If you do not get the email, check your spam
        folder, or sign up again.
      </p>
    </AccessLayout>
  );
}
