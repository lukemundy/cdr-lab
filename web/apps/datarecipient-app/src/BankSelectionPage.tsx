import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { type Bank, listConnections } from "./api/client";
import { useBanks } from "./banks";
import { usePageTitle } from "./brand";

// The bank selection page lists each bank that the web app offers, in the sequence that the API gives, and each bank
// opens its consent page (services/datarecipient/design/consent.md, DR-0801 and DR-0802). The "Connected" label uses
// the query of the home page, so that it shows the same connections (DR-0839).
export function BankSelectionPage() {
  usePageTitle("Connect a bank");
  const banks = useBanks();
  const connections = useQuery({
    queryKey: ["connections"],
    queryFn: ({ signal }) => listConnections(signal),
  });
  const connected = new Set(connections.data?.map((c) => c.bankBrandId));

  return (
    <div className="app-page">
      <h1>Connect a bank</h1>
      {banks.isPending && <LoadingState label="Loading the banks" />}
      {banks.isError && (
        <ErrorState
          problem={{ title: "We could not get the banks", detail: "Try again in a few minutes." }}
        />
      )}
      {banks.data?.banks.length === 0 && <p>No bank is available now. Try again later.</p>}
      {banks.data && banks.data.banks.length > 0 && (
        <>
          <p>Select the bank that has your accounts.</p>
          <ul className="bank-list">
            {banks.data.banks.map((bank) => (
              <li key={bank.bankBrandId}>
                <Link
                  to="/connect/$bankBrandId"
                  params={{ bankBrandId: bank.bankBrandId }}
                  className="bank-item"
                >
                  <BankLogo bank={bank} />
                  <span className="bank-name">{bank.brandName}</span>
                  {connected.has(bank.bankBrandId) && (
                    <span className="bank-connected">Connected</span>
                  )}
                </Link>
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}

// The name of the bank is next to the logo, so the logo has no text alternative of its own. With no copy of the
// logo, the initial of the name is in its place (services/datarecipient/design/participation.md, DR-0723).
export function BankLogo({ bank }: { bank: Pick<Bank, "brandName" | "logoPath"> }) {
  if (bank.logoPath) return <img className="bank-logo" src={bank.logoPath} alt="" />;
  return (
    <span className="bank-logo bank-initial" aria-hidden="true">
      {bank.brandName.charAt(0)}
    </span>
  );
}
