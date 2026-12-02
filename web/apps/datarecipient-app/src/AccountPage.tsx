import { ConsumerButton } from "@cdr-lab/ui/consumer-page";
import { Pagination } from "@cdr-lab/ui/pagination";
import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { formatSignedAmount } from "@cdr-lab/web-platform/cds-format";
import { ProblemError } from "@cdr-lab/web-platform/problem";
import { keepPreviousData, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { Balances, CollectionStatus, formatDate } from "./accounts";
import {
  type AccountDetail,
  type Connection,
  listTransactions,
  readAccount,
  requestCollectionRun,
  type Transaction,
} from "./api/client";
import { BankLogo } from "./BankSelectionPage";
import { useBrand, usePageTitle } from "./brand";
import { NotFoundPage } from "./NotFoundPage";

const notFound = 404;
const needsAttention = 409;
// After the member asks for new data, the page gets the account at this interval until the run ends, for at most
// runWait (services/datarecipient/design/data-collection.md, DR-1004).
const runPoll = 2000;
const runWait = 60_000;

type Refresh =
  | { state: "idle" }
  | { state: "starting" }
  | { state: "waiting"; lastRunAt: string | undefined }
  | { state: "tooSoon"; seconds: number }
  | { state: "failed" }
  | { state: "error" };

type AccountPageProps = { accountId: string; page: number };

// The page of an account (services/datarecipient/design/accounts-and-transactions.md, DR-1107 to DR-1114).
export function AccountPage({ accountId, page }: AccountPageProps) {
  const [refresh, setRefresh] = useState<Refresh>({ state: "idle" });
  const account = useQuery({
    queryKey: ["accounts", accountId],
    queryFn: ({ signal }) => readAccount(accountId, signal),
    refetchInterval: refresh.state === "waiting" ? runPoll : false,
  });

  if (account.error instanceof ProblemError && account.error.status === notFound) {
    return <NotFoundPage />;
  }

  return (
    <div className="app-page account-page">
      {account.isPending && <LoadingState label="Loading the account" />}
      {account.isError && (
        <ErrorState
          problem={{
            title: "We could not get this account",
            detail: "Try again in a few minutes.",
          }}
        />
      )}
      {account.data && (
        <Detail detail={account.data} page={page} refresh={refresh} onRefresh={setRefresh} />
      )}
    </div>
  );
}

type DetailProps = {
  detail: AccountDetail;
  page: number;
  refresh: Refresh;
  onRefresh: (refresh: Refresh) => void;
};

function Detail({ detail: { account, connection }, page, refresh, onRefresh }: DetailProps) {
  usePageTitle(account.displayName);
  const { name } = useBrand();

  return (
    <>
      <h1>{account.displayName}</h1>
      <div className="connection-bank">
        <BankLogo bank={connection} />
        <span className="bank-name">{connection.brandName}</span>
      </div>
      <Balances account={account} />
      <CollectionStatus connection={connection} brand={name} />
      {!connection.needsAttention && !connection.endedByBank && (
        <GetNewData connection={connection} refresh={refresh} onRefresh={onRefresh} />
      )}
      <section aria-labelledby="transactions">
        <h2 id="transactions">Transactions</h2>
        {connection.transactionsShared ? (
          <Transactions accountId={account.accountId} page={page} bank={connection.brandName} />
        ) : (
          <p>
            You did not share the transactions of {connection.brandName} with {name}.
          </p>
        )}
      </section>
      <ConsumerButton variant="secondary" render={<Link to="/home" />}>
        Go to your banks
      </ConsumerButton>
    </>
  );
}

type GetNewDataProps = {
  connection: Connection;
  refresh: Refresh;
  onRefresh: (refresh: Refresh) => void;
};

// The actions to get new data (DR-1004) and all transactions (DR-1345), the wait before the member can ask again
// (DR-1005), and the message when the run that the member started fails (DR-1024).
function GetNewData({ connection, refresh, onRefresh }: GetNewDataProps) {
  const { name } = useBrand();
  const queryClient = useQueryClient();
  const waiting = refresh.state === "waiting";
  const lastRunAt = connection.lastRunAt;

  useEffect(() => {
    if (refresh.state !== "waiting" || lastRunAt === refresh.lastRunAt) return;
    onRefresh(connection.lastRunFailed ? { state: "failed" } : { state: "idle" });
    void queryClient.invalidateQueries({ queryKey: ["transactions"] });
  }, [refresh, lastRunAt, connection.lastRunFailed, onRefresh, queryClient]);

  useEffect(() => {
    if (!waiting) return undefined;
    const timer = setTimeout(() => onRefresh({ state: "idle" }), runWait);
    return () => clearTimeout(timer);
  }, [waiting, onRefresh]);

  async function start(full: boolean) {
    onRefresh({ state: "starting" });
    try {
      const run = await requestCollectionRun(connection.consentId, full);
      onRefresh(
        run.availableAt
          ? { state: "tooSoon", seconds: secondsUntil(run.availableAt) }
          : { state: "waiting", lastRunAt },
      );
    } catch (error) {
      if (error instanceof ProblemError && error.status === needsAttention) {
        onRefresh({ state: "idle" });
        void queryClient.invalidateQueries({ queryKey: ["accounts"] });
        return;
      }
      onRefresh({ state: "error" });
    }
  }

  const busy = refresh.state === "starting" || waiting;

  return (
    <div className="account-refresh">
      <ConsumerButton
        variant="secondary"
        render={(props) => (
          <button {...props} type="button" onClick={() => void start(false)} disabled={busy} />
        )}
      >
        Get new data
      </ConsumerButton>
      {connection.transactionsShared && (
        <ConsumerButton
          variant="secondary"
          render={(props) => (
            <button {...props} type="button" onClick={() => void start(true)} disabled={busy} />
          )}
        >
          Get all transactions
        </ConsumerButton>
      )}
      {waiting && (
        <LoadingState label={`${name} is getting new data from ${connection.brandName}`} />
      )}
      {refresh.state === "tooSoon" && (
        <output className="app-notice">
          You asked for new data recently. You can ask again in {refresh.seconds}{" "}
          {refresh.seconds === 1 ? "second" : "seconds"}.
        </output>
      )}
      {refresh.state === "failed" && (
        <ErrorState
          problem={{
            title: `${name} could not get new data from ${connection.brandName}`,
            detail: "This page shows the data from the last update. Try again later.",
          }}
        />
      )}
      {refresh.state === "error" && (
        <ErrorState
          problem={{ title: "We could not get new data", detail: "Try again in a few minutes." }}
        />
      )}
    </div>
  );
}

type TransactionsProps = { accountId: string; page: number; bank: string };

// The transactions, 25 to a page, the newest first (DR-1109 to DR-1112).
function Transactions({ accountId, page, bank }: TransactionsProps) {
  const navigate = useNavigate();
  const list = useQuery({
    queryKey: ["transactions", accountId, page],
    queryFn: ({ signal }) => listTransactions(accountId, page, signal),
    placeholderData: keepPreviousData,
  });

  if (list.isPending) return <LoadingState label="Loading the transactions" />;
  if (list.isError) {
    return (
      <ErrorState
        problem={{
          title: "We could not get the transactions",
          detail: "Try again in a few minutes.",
        }}
      />
    );
  }
  if (list.data.totalRecords === 0) {
    return <p>{bank} gave no transactions of this account for the period that we collect.</p>;
  }

  return (
    <>
      <ul className="transaction-list">
        {list.data.transactions.map((transaction, index) => (
          // oxlint-disable-next-line react/no-array-index-key -- a transaction has no ID of the data recipient, and a page does not change order.
          <TransactionItem key={index} transaction={transaction} />
        ))}
      </ul>
      <Pagination
        page={page}
        pageCount={list.data.totalPages}
        rowCount={list.data.totalRecords}
        onPageChange={(to) => void navigate({ to: ".", search: { page: to } })}
      />
    </>
  );
}

function TransactionItem({ transaction }: { transaction: Transaction }) {
  return (
    <li className="transaction">
      <span className="transaction-date">{formatDate(transaction.effectiveTime)}</span>
      <span className="transaction-description">{transaction.description}</span>
      {transaction.pending && <span className="transaction-pending">Pending</span>}
      <span className="transaction-amount">{formatSignedAmount(transaction.amount)}</span>
    </li>
  );
}

// The wait goes up to the next whole second, so that the page never tells the member to ask before the data recipient
// permits it.
function secondsUntil(time: string): number {
  return Math.max(1, Math.ceil((Date.parse(time) - Date.now()) / 1000));
}
