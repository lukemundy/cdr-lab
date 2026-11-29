import { ConsumerButton } from "@cdr-lab/ui/consumer-page";
import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { Balances, CollectionStatus, formatDate } from "./accounts";
import { type Connection, listConnections } from "./api/client";
import { BankLogo } from "./BankSelectionPage";
import { useBrand, usePageTitle } from "./brand";

// While the first run of a connection is in progress, the page gets the connections again at this interval.
const collectingPoll = 2000;

// The home page shows the connections of the member, the newest first, each with its accounts, or says that the
// member has no connected bank (services/datarecipient/design/accounts-and-transactions.md, DR-1100 to DR-1106). After
// a new connection, it says that the brand is getting the data (services/datarecipient/design/authorisation.md,
// DR-0917).
export function HomePage({ connected }: { connected?: string | undefined }) {
  usePageTitle("Your banks");
  const { name } = useBrand();
  const connections = useQuery({
    queryKey: ["connections"],
    queryFn: ({ signal }) => listConnections(signal),
    refetchInterval: (query) =>
      query.state.data?.some((c) => c.collecting) ? collectingPoll : false,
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
        <ul className="connection-list" aria-label="Your connected banks">
          {connections.data.map((c) => (
            <ConnectionItem key={c.consentId} connection={c} brand={name} />
          ))}
        </ul>
      )}
      <ConsumerButton render={<Link to="/connect" />}>Connect a bank</ConsumerButton>
    </div>
  );
}

function ConnectionItem({ connection, brand }: { connection: Connection; brand: string }) {
  const heading = `connection-${connection.consentId}`;

  return (
    <li className="connection" aria-labelledby={heading}>
      <div className="connection-bank">
        <BankLogo bank={connection} />
        <h2 id={heading} className="bank-name">
          {connection.brandName}
        </h2>
      </div>
      {/* A notice also ends a connection that needs attention, and it gives no replacement (DR-1259). */}
      {connection.endedByBank ? (
        <EndedByBank connection={connection} brand={brand} />
      ) : (
        connection.needsAttention && <NeedsAttention connection={connection} brand={brand} />
      )}
      <CollectionStatus connection={connection} brand={brand} />
      {connection.accounts.length > 0 && (
        <ul className="account-list" aria-label={`Your accounts at ${connection.brandName}`}>
          {connection.accounts.map((account) => (
            <li key={account.accountId} className="account-item">
              <Link
                to="/accounts/$accountId"
                params={{ accountId: account.accountId }}
                className="account-name"
              >
                {account.displayName}
              </Link>
              <Balances account={account} />
            </li>
          ))}
        </ul>
      )}
    </li>
  );
}

// After a notice, the brand keeps the data until the end of the use consent or its withdrawal (DR-1258).
function EndedByBank({ connection, brand }: { connection: Connection; brand: string }) {
  return (
    <div className="connection-attention">
      <p>
        {connection.brandName} stopped the sharing with {brand}. {brand} keeps the data that it
        collected until {formatDate(connection.expiresAt)}, or until you delete it.
      </p>
      <ConsumerButton variant="secondary" render={<Link to="/data-sharing" />}>
        Go to data sharing
      </ConsumerButton>
    </div>
  );
}

// The bank ended the sharing with no notice, and the member can connect the bank again (DR-1022, DR-0919).
function NeedsAttention({ connection, brand }: { connection: Connection; brand: string }) {
  return (
    <div className="connection-attention">
      <p>
        {connection.brandName} stopped the sharing with {brand}. {brand} gets no new data from{" "}
        {connection.brandName}.
      </p>
      <ConsumerButton
        variant="secondary"
        render={
          <Link
            to="/connect/$bankBrandId"
            params={{ bankBrandId: connection.bankBrandId }}
            search={{ replaces: connection.consentId }}
          />
        }
      >
        Connect {connection.brandName} again
      </ConsumerButton>
    </div>
  );
}
