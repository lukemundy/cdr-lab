import { ConsumerButton } from "@cdr-lab/ui/consumer-page";
import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { listConnections } from "./api/client";
import { BankLogo } from "./BankSelectionPage";
import { useBrand, usePageTitle } from "./brand";

// The home page shows the connections of the member, the newest first, or says that the member has no connected bank
// (services/datarecipient/design/accounts-and-transactions.md, DR-1100 and DR-1101). After a new connection, it says
// that the brand is getting the data (services/datarecipient/design/authorisation.md, DR-0917).
export function HomePage({ connected }: { connected?: string | undefined }) {
  usePageTitle("Your banks");
  const { name } = useBrand();
  const connections = useQuery({
    queryKey: ["connections"],
    queryFn: ({ signal }) => listConnections(signal),
  });
  const newConnection = connections.data?.find((c) => c.bankBrandId === connected);

  return (
    <div className="app-page">
      <h1>Your banks</h1>
      {newConnection && (
        <output className="app-notice">
          You connected {newConnection.brandName}. {name} is getting your data.
        </output>
      )}
      {connections.isPending && <LoadingState label="Loading your banks" />}
      {connections.isError && (
        <ErrorState
          problem={{ title: "We could not get your banks", detail: "Try again in a few minutes." }}
        />
      )}
      {connections.data?.length === 0 && <p>You have no connected bank.</p>}
      {connections.data && connections.data.length > 0 && (
        <ul className="bank-list connection-list" aria-label="Your connected banks">
          {connections.data.map((c) => (
            <li key={c.consentId} className="bank-item">
              <BankLogo bank={c} />
              <span className="bank-name">{c.brandName}</span>
            </li>
          ))}
        </ul>
      )}
      <ConsumerButton render={<Link to="/connect" />}>Connect a bank</ConsumerButton>
    </div>
  );
}
