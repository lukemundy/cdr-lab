import { ConsumerFooter, ConsumerNavItem, PasswordStatement } from "@cdr-lab/ui/consumer-page";
import { Link } from "@tanstack/react-router";
import { useRef, type ReactNode } from "react";

import { useBrand } from "./brand";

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
              {/* The sign-in page is not in the router yet, so the link is a plain link. */}
              <ConsumerNavItem href="/sign-in">Sign in</ConsumerNavItem>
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
