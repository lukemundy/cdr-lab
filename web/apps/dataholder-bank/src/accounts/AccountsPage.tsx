import { DescriptionItem, DescriptionList } from "@cdr-lab/ui/description-list";
import { ConsumerCard } from "@cdr-lab/ui/consumer-page";
import { Link as TextLink } from "@cdr-lab/ui/link";
import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { PageHeading } from "@cdr-lab/web-platform/page-heading";
import { categoryLabels, formatAmount } from "@cdr-lab/web-platform/cds-format";
import { Link } from "@tanstack/react-router";

import { problemOf, type Account } from "../api/client";
import { usePageTitle } from "../brand";
import { SignedIn, useSessionEndedBy } from "../session/session";

import { useAccounts } from "./useAccounts";

export function AccountsPage() {
  usePageTitle("Accounts");

  return <SignedIn>{() => <Accounts />}</SignedIn>;
}

function Accounts() {
  const accounts = useAccounts();
  const ended = useSessionEndedBy(accounts.error);
  const all = accounts.data?.accounts ?? [];
  const open = all.filter((a) => a.openStatus === "OPEN");
  const closed = all.filter((a) => a.openStatus === "CLOSED");

  return (
    <ConsumerCard>
      <PageHeading>Your accounts</PageHeading>
      {(accounts.isPending || ended) && <LoadingState label="Loading your accounts" />}
      {accounts.isError && !ended && <ErrorState problem={problemOf(accounts.error)} />}
      {accounts.data && open.length === 0 && (
        <>
          {/* CDR Rules, rule 1.10B(1)(b): a customer with no open account is not eligible to share. */}
          <p>
            {all.length === 0
              ? "You don't have an account with us yet."
              : "You don't have an open account."}
          </p>
          <p>
            You can't share your data under the Consumer Data Right until you have an open account.
          </p>
          <p>
            <TextLink render={<Link to="/products" />}>Open an account</TextLink>
          </p>
        </>
      )}
      {open.length > 0 && <AccountGroup heading="Open accounts" accounts={open} />}
      {closed.length > 0 && <AccountGroup heading="Closed accounts" accounts={closed} />}
    </ConsumerCard>
  );
}

function AccountGroup({ heading, accounts }: { heading: string; accounts: Account[] }) {
  return (
    <section aria-label={heading}>
      <h2>{heading}</h2>
      <ul className="account-list">
        {accounts.map((account) => (
          <li key={account.accountId} className="account-card" data-status={account.openStatus}>
            <img className="account-mark" src="/brand/mark.svg" alt="" />
            <h3>
              <Link
                to="/accounts/$accountId"
                params={{ accountId: account.accountId }}
                className="inline-flex min-h-control items-center rounded-sm text-link underline underline-offset-2 hover:decoration-2 focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-focus"
              >
                {account.displayName}
              </Link>
            </h3>
            <AccountTerms account={account} />
          </li>
        ))}
      </ul>
    </section>
  );
}

export function AccountTerms({ account }: { account: Account }) {
  return (
    <DescriptionList>
      <DescriptionItem term="Product">{account.productName}</DescriptionItem>
      <DescriptionItem term="Type">{categoryLabels[account.productCategory]}</DescriptionItem>
      <DescriptionItem term="Account number">{account.maskedNumber}</DescriptionItem>
      <DescriptionItem term="Balance">
        {formatAmount(account.balance.currentBalance)}
      </DescriptionItem>
      <DescriptionItem term="Available">
        {formatAmount(account.balance.availableBalance)}
      </DescriptionItem>
    </DescriptionList>
  );
}
