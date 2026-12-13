import { ConsumerButton, ConsumerCard } from "@cdr-lab/ui/consumer-page";
import { Link } from "@tanstack/react-router";

import { usePageTitle } from "./brand";

export function NotFoundPage() {
  usePageTitle("Page not found");

  return (
    <div className="app-page">
      <ConsumerCard>
        <h1>Page not found</h1>
        <p>This page doesn&apos;t exist or isn&apos;t available right now.</p>
        <ConsumerButton render={(props) => <Link {...props} to="/" />}>Back to home</ConsumerButton>
      </ConsumerCard>
    </div>
  );
}
