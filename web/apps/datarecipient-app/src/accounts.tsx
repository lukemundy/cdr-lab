import { DescriptionItem, DescriptionList } from "@cdr-lab/ui/description-list";
import { LocalTime } from "@cdr-lab/ui/local-time";
import { categoryLabel, formatAmount } from "@cdr-lab/web-platform/cds-format";

import type { Account, Connection } from "./api/client";

// No timeZone: the date is in the browser's time zone.
const dateFormat = new Intl.DateTimeFormat("en-AU", {
  day: "numeric",
  month: "long",
  year: "numeric",
});

export function formatDate(dateTime: string): string {
  return dateFormat.format(new Date(dateTime));
}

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

// After a notice from the bank, the home page message shows the end of the consent.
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
