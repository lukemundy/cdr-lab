import { DescriptionItem, DescriptionList } from "@cdr-lab/ui/description-list";
import { LocalTime } from "@cdr-lab/ui/local-time";
import { categoryLabel, formatAmount } from "@cdr-lab/web-platform/cds-format";

import type { Account, Connection } from "./api/client";

// No timeZone: the date is in the time zone of the browser (packages/ui/design/content.md, UI-0147).
const dateFormat = new Intl.DateTimeFormat("en-AU", {
  day: "numeric",
  month: "long",
  year: "numeric",
});

export function formatDate(dateTime: string): string {
  return dateFormat.format(new Date(dateTime));
}

// The balances of an account (services/datarecipient/design/accounts-and-transactions.md, DR-1104). A balance that the
// bank did not give is "Not set".
export function Balances({ account }: { account: Account }) {
  return (
    <DescriptionList>
      <DescriptionItem term="Type">{categoryLabel(account.productCategory)}</DescriptionItem>
      <DescriptionItem term="Balance">
        {account.currentBalance && formatAmount(account.currentBalance)}
      </DescriptionItem>
      <DescriptionItem term="Available">
        {account.availableBalance && formatAmount(account.availableBalance)}
      </DescriptionItem>
    </DescriptionList>
  );
}

// The time of the last successful run and the end of the consent (DR-1102), or the first run in progress (DR-1103).
// After a notice of the bank, the message of the home page gives the end of the consent (DR-1258).
export function CollectionStatus({ connection, brand }: { connection: Connection; brand: string }) {
  return (
    <>
      {connection.lastCollectedAt ? (
        <p>
          Updated <LocalTime value={connection.lastCollectedAt} />.
        </p>
      ) : (
        <p>
          {brand} is getting your data from {connection.brandName}.
        </p>
      )}
      {!connection.endedByBank && <p>Sharing ends on {formatDate(connection.expiresAt)}.</p>}
    </>
  );
}
