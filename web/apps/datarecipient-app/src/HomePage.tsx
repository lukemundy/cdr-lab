import { ConsumerButton } from "@cdr-lab/ui/consumer-page";
import { Link } from "@tanstack/react-router";

import { usePageTitle } from "./brand";

// The member has no connection until the connection of a bank is in the web app
// (services/datarecipient/design/accounts-and-transactions.md, DR-1100). The action opens the bank selection page
// (services/datarecipient/design/consent.md, DR-0800).
export function HomePage() {
  usePageTitle("Your banks");

  return (
    <div className="app-page">
      <h1>Your banks</h1>
      <p>You have no connected bank.</p>
      <ConsumerButton render={<Link to="/connect" />}>Connect a bank</ConsumerButton>
    </div>
  );
}
