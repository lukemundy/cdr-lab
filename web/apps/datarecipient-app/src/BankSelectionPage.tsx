import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { useQuery } from "@tanstack/react-query";

import { type Bank, listBanks } from "./api/client";
import { usePageTitle } from "./brand";

// The bank selection page lists each bank that the web app offers, in the sequence that the API gives
// (services/datarecipient/design/consent.md, DR-0801).
export function BankSelectionPage() {
  usePageTitle("Connect a bank");
  const banks = useQuery({ queryKey: ["banks"], queryFn: ({ signal }) => listBanks(signal) });

  return (
    <div className="app-page">
      <h1>Connect a bank</h1>
      {banks.isPending && <LoadingState label="Loading the banks" />}
      {banks.isError && (
        <ErrorState
          problem={{ title: "We could not get the banks", detail: "Try again in a few minutes." }}
        />
      )}
      {banks.data?.length === 0 && <p>No bank is available now. Try again later.</p>}
      {banks.data && banks.data.length > 0 && (
        <>
          <p>Select the bank that has your accounts.</p>
          <ul className="bank-list">
            {banks.data.map((bank) => (
              <li key={bank.bankBrandId} className="bank-item">
                <BankLogo bank={bank} />
                <span className="bank-name">{bank.brandName}</span>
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
export function BankLogo({ bank }: { bank: Bank }) {
  if (bank.logoPath) return <img className="bank-logo" src={bank.logoPath} alt="" />;
  return (
    <span className="bank-logo bank-initial" aria-hidden="true">
      {bank.brandName.charAt(0)}
    </span>
  );
}
