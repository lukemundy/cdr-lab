import { ConsumerButton } from "@cdr-lab/ui/consumer-page";
import { DescriptionItem, DescriptionList } from "@cdr-lab/ui/description-list";
import { LocalTime } from "@cdr-lab/ui/local-time";
import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { StatusBadge, type StatusBadgeProps } from "@cdr-lab/ui/status-badge";
import { PageHeading } from "@cdr-lab/web-platform/page-heading";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useId } from "react";

import { formatDate } from "./accounts";
import { type ConsentSummary, type DataCluster, listConsents } from "./api/client";
import { BankLogo } from "./BankSelectionPage";
import { useBrand, usePageTitle } from "./brand";
import { consentText } from "./consent/versions";
import { WithdrawConsent } from "./WithdrawConsent";

type Status = ConsentSummary["status"];

// The text and the tone of the status badge of each state (services/datarecipient/design/consumer-dashboard.md,
// DR-1162 to DR-1167 and DR-1254).
const statuses: Record<
  Status,
  { label: string; tone: StatusBadgeProps["tone"]; current: boolean }
> = {
  waiting: { label: "Waiting for the bank", tone: "info", current: true },
  active: { label: "Active", tone: "success", current: true },
  needs_attention: { label: "Needs attention", tone: "warning", current: true },
  ended_by_bank: { label: "Ended by the bank", tone: "warning", current: true },
  expired: { label: "Expired", tone: "neutral", current: false },
  withdrawn: { label: "Withdrawn", tone: "neutral", current: false },
  not_connected: { label: "Not connected", tone: "neutral", current: false },
};

// The term of the time of the end of each ended state (DR-1165 to DR-1167).
const endTerms: Partial<Record<Status, string>> = {
  expired: "Expired",
  withdrawn: "Withdrawn",
  not_connected: "Ended",
};

// The query runs at each load of the page, so that the page shows the state at the time of the request
// (services/datarecipient/design/consumer-dashboard.md, DR-1160).
export function DataSharingPage() {
  usePageTitle("Data sharing");
  const { name, contactEmail } = useBrand();
  const consents = useQuery({
    queryKey: ["consents"],
    queryFn: ({ signal }) => listConsents(signal),
  });
  const all = consents.data ?? [];
  const current = all.filter((c) => statuses[c.status].current);
  const ended = all.filter((c) => !statuses[c.status].current);

  return (
    <div className="app-page">
      <PageHeading>Data sharing</PageHeading>
      {consents.isPending && <LoadingState label="Loading your data sharing" />}
      {consents.isError && (
        <ErrorState
          problem={{
            title: "We could not get your data sharing",
            detail: "Try again in a few minutes.",
          }}
        />
      )}
      {consents.data?.length === 0 && (
        <>
          <p>You share no data with {name}.</p>
          <ConsumerButton render={<Link to="/connect" />}>Connect a bank</ConsumerButton>
        </>
      )}
      {current.length > 0 && <ConsentGroup heading="Current consents" consents={current} />}
      {ended.length > 0 && <ConsentGroup heading="Ended consents" consents={ended} />}
      <YourRecords contactEmail={contactEmail} />
    </div>
  );
}

// The server gives the JSON file as an attachment with its file name, so the download is a plain link (DR-1308).
function YourRecords({ contactEmail }: { contactEmail: string }) {
  const id = useId();

  return (
    <section aria-labelledby={id} className="consent-group">
      <h2 id={id}>Your records</h2>
      <p>
        You can get copies of the records of your consents and of our collections of your data at
        any time, at no cost. Download or print them here, or send an email to {contactEmail}.
      </p>
      <div className="records-actions">
        <ConsumerButton href="/api/records" download>
          Download records
        </ConsumerButton>
        <ConsumerButton variant="secondary" render={<Link to="/data-sharing/records" />}>
          Print records
        </ConsumerButton>
      </div>
    </section>
  );
}

function ConsentGroup({ heading, consents }: { heading: string; consents: ConsentSummary[] }) {
  const id = useId();

  return (
    <section aria-labelledby={id} className="consent-group">
      <h2 id={id}>{heading}</h2>
      <ul className="connection-list">
        {consents.map((consent) => (
          <li key={consent.consentId}>
            <ConsentCard consent={consent} />
          </li>
        ))}
      </ul>
    </section>
  );
}

function ConsentCard({ consent }: { consent: ConsentSummary }) {
  const { name } = useBrand();
  const text = consentText(consent.consentVersion);
  const status = statuses[consent.status];
  const heading = useId();
  const period = text.sharingPeriods.find((p) => p.days === consent.sharingDays);

  return (
    <article aria-labelledby={heading} className="connection">
      <div className="connection-bank">
        <BankLogo bank={consent} />
        <h3 id={heading} className="bank-name">
          {consent.brandName}
        </h3>
        <StatusBadge tone={status.tone}>{status.label}</StatusBadge>
      </div>
      {consent.status === "needs_attention" && <p>{consent.brandName} stopped the sharing.</p>}
      {consent.status === "ended_by_bank" && consent.expiresAt && (
        <p>
          {consent.brandName} stopped the sharing. {name} keeps your data until{" "}
          {formatDate(consent.expiresAt)}, or until you delete it.
        </p>
      )}
      <DescriptionList>
        <DescriptionItem term="Consent given">
          <LocalTime value={consent.givenAt} seconds />
        </DescriptionItem>
        <DescriptionItem term="Sharing period">
          {period?.label ?? `${consent.sharingDays} days`}
        </DescriptionItem>
        <EndItems consent={consent} />
      </DescriptionList>
      <h4>Use of your data</h4>
      <text.Use brand={name} />
      <p>
        {consent.status === "active"
          ? "We collect your data one time each day, and also when you ask for new data."
          : "We do not collect your data."}
      </p>
      <h4>Data</h4>
      <ul className="consent-clusters">
        {consent.dataClusters.map((cluster) => (
          <li key={cluster.scope}>
            <Cluster cluster={cluster} text={text} />
          </li>
        ))}
      </ul>
      {status.current && <WithdrawConsent consent={consent} />}
    </article>
  );
}

// The time of the notice of the bank shows also after the end of the consent (DR-1255).
function EndItems({ consent }: { consent: ConsentSummary }) {
  return (
    <>
      {consent.collectionEndedAt && (
        <DescriptionItem term="Ended by the bank">
          <LocalTime value={consent.collectionEndedAt} seconds />
        </DescriptionItem>
      )}
      <EndOfConsent consent={consent} />
    </>
  );
}

function EndOfConsent({ consent }: { consent: ConsentSummary }) {
  const endTerm = endTerms[consent.status];

  if (endTerm && consent.endedAt) {
    return (
      <>
        <DescriptionItem term={endTerm}>
          <LocalTime value={consent.endedAt} seconds />
        </DescriptionItem>
        <DescriptionItem term="Data deleted">
          {consent.dataDeletedAt ? (
            <LocalTime value={consent.dataDeletedAt} seconds />
          ) : (
            "We delete your data within 1 hour of the end of the consent."
          )}
        </DescriptionItem>
      </>
    );
  }

  return (
    <DescriptionItem term={consent.status === "ended_by_bank" ? "Data kept until" : "Sharing ends"}>
      {consent.expiresAt
        ? formatDate(consent.expiresAt)
        : `We show the date when ${consent.brandName} completes the connection.`}
    </DescriptionItem>
  );
}

type ConsentText = ReturnType<typeof consentText>;

// The words of the consent page that the member agreed to (DR-1168).
function Cluster({ cluster, text }: { cluster: DataCluster; text: ConsentText }) {
  const language =
    cluster.scope === "bank:transactions:read" ? text.transactionCluster : text.accountCluster;
  const id = useId();

  return (
    <section aria-labelledby={id}>
      <p id={id} className="consent-cluster-name">
        {language.title}
      </p>
      <p>{language.permissions.join(", ")}</p>
      {cluster.firstCollectedAt && cluster.lastCollectedAt ? (
        <DescriptionList>
          <DescriptionItem term="First collected">
            <LocalTime value={cluster.firstCollectedAt} seconds />
          </DescriptionItem>
          <DescriptionItem term="Last collected">
            <LocalTime value={cluster.lastCollectedAt} seconds />
          </DescriptionItem>
          <DescriptionItem term="Successful collections">
            {String(cluster.collections)}
          </DescriptionItem>
        </DescriptionList>
      ) : (
        <p>No data collected</p>
      )}
    </section>
  );
}
