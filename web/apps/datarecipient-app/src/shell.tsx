import { ConsumerFooter, ConsumerNavItem, PasswordStatement } from "@cdr-lab/ui/consumer-page";
import { useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { useRef, type ReactNode } from "react";

import { signOut } from "./api/client";
import { useBrand } from "./brand";
import { memberDetailsKey, sessionKey, useSession } from "./session";

// The header and the footer of each page (services/datarecipient/design/web-app.md, Presentation and Statements).
export function Shell({ children }: { children: ReactNode }) {
  const { name } = useBrand();
  const main = useRef<HTMLElement>(null);

  return (
    <div data-density="comfortable" className="app">
      <a
        href="#main-content"
        // The handler moves the focus itself, so that the router does not act on the fragment.
        onClick={(event) => {
          event.preventDefault();
          main.current?.focus();
        }}
        className="app-skip"
      >
        Skip to content
      </a>
      <header className="app-header">
        <div className="app-header-in">
          <Link to="/" className="app-home">
            <img className="app-logo" src="/brand/logo.svg" alt={name} />
          </Link>
          <nav aria-label="Main">
            <ul className="app-nav">
              <SessionNavItems />
            </ul>
          </nav>
        </div>
      </header>
      <main id="main-content" ref={main} tabIndex={-1} className="app-main">
        {children}
      </main>
      <ConsumerFooter>
        {/* CDS: Common Authentication Standards. A consumer can open each page first, so each page says it. */}
        <PasswordStatement>
          {name} never needs your bank password. Never share your bank password with anyone.
        </PasswordStatement>
        <p>{name} is a demonstration and not a real service. Give only invented details.</p>
        <nav aria-label="Policies">
          <ul className="app-policies">
            <li>
              <Link to="/privacy-policy">Privacy policy</Link>
            </li>
            <li>
              <Link to="/cdr-policy">CDR policy</Link>
            </li>
          </ul>
        </nav>
      </ConsumerFooter>
    </div>
  );
}

// When the member is signed in, the header has the home page, the consumer dashboard, the member details page and the
// sign-out control (services/datarecipient/design/web-app.md, DR-0221).
function SessionNavItems() {
  const session = useSession();
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  if (!session.isSuccess) {
    return <ConsumerNavItem render={<Link to="/sign-in" />}>Sign in</ConsumerNavItem>;
  }

  // After a failed sign-out, the session can still be valid, and the new query of the session shows it.
  async function end() {
    const signedOut = await signOut().then(
      () => true,
      () => false,
    );
    if (signedOut) await navigate({ to: "/" });
    queryClient.removeQueries({ queryKey: memberDetailsKey });
    await queryClient.resetQueries({ queryKey: sessionKey });
  }

  return (
    <>
      <ConsumerNavItem render={<Link to="/home" />}>Home</ConsumerNavItem>
      <ConsumerNavItem render={<Link to="/data-sharing" />}>Data sharing</ConsumerNavItem>
      <ConsumerNavItem render={<Link to="/member-details" />}>Your details</ConsumerNavItem>
      <ConsumerNavItem
        render={(props) => <button {...props} type="button" onClick={() => void end()} />}
      >
        Sign out
      </ConsumerNavItem>
    </>
  );
}
