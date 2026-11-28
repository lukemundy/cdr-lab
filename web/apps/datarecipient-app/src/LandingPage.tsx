import { ConsumerButton } from "@cdr-lab/ui/consumer-page";

import { useBrand, usePageTitle } from "./brand";
import { BrandPhoto } from "./photo";

// The landing page says what the app does before the consumer gives personal information
// (services/datarecipient/design/web-app.md, DR-0214). It shows no account data.
export function LandingPage() {
  usePageTitle("Home");
  const { name } = useBrand();

  return (
    <div className="landing">
      <section className="landing-hero" aria-labelledby="landing-heading">
        <div className="landing-hero-in">
          <div className="landing-text">
            <h1 id="landing-heading">See all your bank accounts in one place.</h1>
            <p>
              Connect your banks with the Consumer Data Right. You choose what {name} sees, and you
              can stop sharing at any time.
            </p>
            {/* The sign-up and the sign-in pages are not in the router yet, so the links are plain links. */}
            <div className="landing-actions">
              <ConsumerButton href="/sign-up">Sign up</ConsumerButton>
              <a href="/sign-in" className="landing-sign-in">
                Sign in
              </a>
            </div>
          </div>
          <BrandPhoto file="hero.webp" className="landing-photo" />
        </div>
      </section>
      <ul className="landing-points">
        <li>
          <h2>Your data, your choice</h2>
          <p>
            {name} gets your bank data only with your consent, and only for the time that you
            choose.
          </p>
        </li>
        <li>
          <h2>Stop sharing at any time</h2>
          <p>Your bank shows each consent that you give, and you can stop the sharing there.</p>
        </li>
      </ul>
    </div>
  );
}
