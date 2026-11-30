import { ConsumerButton } from "@cdr-lab/ui/consumer-page";
import { DescriptionItem, DescriptionList } from "@cdr-lab/ui/description-list";
import { LocalTime } from "@cdr-lab/ui/local-time";
import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { PageHeading } from "@cdr-lab/web-platform/page-heading";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { type ReactNode, useId } from "react";

import {
  type ConsentRecord,
  getRecords,
  type NoContentRecord,
  type RecordsConsent,
} from "./api/client";
import { usePageTitle } from "./brand";
import { browser } from "./navigation";

type Of<K extends ConsentRecord["kind"]> = Extract<ConsentRecord, { kind: K }>;

// The words of the enum values of the copy, for a person (services/datarecipient/design/copy-of-the-records.md).
const triggers: Record<Of<"collection_succeeded">["trigger"], string> = {
  first: "First collection after the connection",
  scheduled: "Daily collection",
  member: "You asked for new data",
};

const failures: Record<Of<"collection_failed">["reason"], string> = {
  arrangement_ended: "The bank ended the arrangement.",
  software_product_not_active: "Our software product was not active on the CDR Register.",
  bank_unavailable: "The bank was not available.",
  response_not_valid: "The response of the bank was not valid.",
};

const notifications: Record<Of<"notification_sent">["notificationKind"], string> = {
  receipt_consent: "CDR receipt of the consent",
  receipt_withdrawal: "CDR receipt of the withdrawal",
  collection_expiry: "Collection expiry notification",
  ninety_day: "90-day notification",
};

// The page shows the same records as the JSON file, in the same sequence (DR-1311).
export function RecordsPage() {
  usePageTitle("Your records");
  const records = useQuery({
    queryKey: ["records"],
    queryFn: ({ signal }) => getRecords(signal),
  });

  return (
    <div className="app-page">
      <PageHeading>Your records</PageHeading>
      <div className="records-actions">
        <ConsumerButton
          render={(props) => <button {...props} type="button" onClick={() => browser.print()} />}
        >
          Print
        </ConsumerButton>
        <ConsumerButton variant="secondary" render={<Link to="/data-sharing" />}>
          Back to data sharing
        </ConsumerButton>
      </div>
      {records.isPending && <LoadingState label="Loading your records" />}
      {records.isError && (
        <ErrorState
          problem={{
            title: "We could not get your records",
            detail: "Try again in a few minutes.",
          }}
        />
      )}
      {records.data && (
        <>
          <DescriptionList>
            <DescriptionItem term="Data recipient">{records.data.brandName}</DescriptionItem>
            <DescriptionItem term="Accreditation number">
              {records.data.accreditationNumber}
            </DescriptionItem>
            <DescriptionItem term="Copy made">
              <LocalTime value={records.data.createdAt} seconds />
            </DescriptionItem>
          </DescriptionList>
          {records.data.consents.length === 0 && <p>You have no consents.</p>}
          {records.data.consents.map((consent) => (
            <Consent key={consent.consentId} consent={consent} />
          ))}
          <NoContent records={records.data.recordsWithNoContent} />
        </>
      )}
    </div>
  );
}

function Consent({ consent }: { consent: RecordsConsent }) {
  const heading = useId();

  return (
    <section aria-labelledby={heading} className="records-consent">
      <h2 id={heading}>{consent.bankName ?? consent.bankBrandId}</h2>
      <DescriptionList>
        <DescriptionItem term="Consent ID">{consent.consentId}</DescriptionItem>
        <DescriptionItem term="Bank brand ID">{consent.bankBrandId}</DescriptionItem>
        <DescriptionItem term="Status">{consent.statusText}</DescriptionItem>
        <DescriptionItem term="Sharing period">{consent.sharingPeriod}</DescriptionItem>
        <DescriptionItem term="Version of the consent text">
          {String(consent.consentVersion)}
        </DescriptionItem>
        {consent.cdrArrangementId && (
          <DescriptionItem term="Arrangement ID">{consent.cdrArrangementId}</DescriptionItem>
        )}
        <DescriptionItem term="Scopes">{consent.scopes.join(", ")}</DescriptionItem>
      </DescriptionList>
      <h3>Use of your data</h3>
      <p>{consent.use}</p>
      <h3>Data</h3>
      <ul>
        {consent.dataClusters.map((cluster) => (
          <li key={cluster.title}>
            {cluster.title}: {cluster.permissions.join(", ")}
          </li>
        ))}
      </ul>
      <h3>Records</h3>
      <ol className="records-list">
        {consent.records.map((record) => (
          <li key={`${record.recordedAt} ${record.kind}`} className="record">
            <Record record={record} />
          </li>
        ))}
      </ol>
    </section>
  );
}

function Record({ record }: { record: ConsentRecord }) {
  const { name, items } = recordText(record);

  return (
    <>
      <p className="record-name">{name}</p>
      <DescriptionList>
        <DescriptionItem term="Time of the event">
          <LocalTime value={record.occurredAt} seconds />
        </DescriptionItem>
        <DescriptionItem term="Recorded">
          <LocalTime value={record.recordedAt} seconds />
        </DescriptionItem>
        {items}
      </DescriptionList>
    </>
  );
}

// The name of each kind of record and its items (DR-1319 to DR-1328).
function recordText(record: ConsentRecord): { name: string; items?: ReactNode } {
  switch (record.kind) {
    case "consent_given":
      return {
        name: "You gave the consent",
        items: record.replacesConsentId && (
          <DescriptionItem term="Replaces consent">{record.replacesConsentId}</DescriptionItem>
        ),
      };
    case "authorisation_granted":
      return {
        name: "The bank gave the authorisation",
        items: (
          <>
            <DescriptionItem term="Arrangement ID">{record.cdrArrangementId}</DescriptionItem>
            <DescriptionItem term="Consent expires">
              <LocalTime value={record.expiresAt} seconds />
            </DescriptionItem>
          </>
        ),
      };
    case "authorisation_not_granted":
      return {
        name: "The connection ended with no authorisation",
        items: <DescriptionItem term="Error code">{record.errorCode}</DescriptionItem>,
      };
    case "collection_succeeded":
      return {
        name: "We collected your data",
        items: (
          <>
            <DescriptionItem term="Started">
              <LocalTime value={record.startedAt} seconds />
            </DescriptionItem>
            <DescriptionItem term="Trigger">{triggers[record.trigger]}</DescriptionItem>
            <DescriptionItem term="Accounts">{String(record.accounts)}</DescriptionItem>
            <DescriptionItem term="Transactions">{String(record.transactions)}</DescriptionItem>
          </>
        ),
      };
    case "collection_failed":
      return {
        name: "A collection of your data failed",
        items: (
          <>
            <DescriptionItem term="Started">
              <LocalTime value={record.startedAt} seconds />
            </DescriptionItem>
            <DescriptionItem term="Trigger">{triggers[record.trigger]}</DescriptionItem>
            <DescriptionItem term="Reason">{failures[record.reason]}</DescriptionItem>
          </>
        ),
      };
    case "notice_from_bank":
      return {
        name: "The bank ended the sharing",
        items: (
          <DescriptionItem term="Bank">
            {record.dataHolderBrandName ?? record.dataHolderBrandId}
          </DescriptionItem>
        ),
      };
    case "consent_withdrawn":
      return {
        name: "You withdrew the consent",
        items: (
          <>
            <DescriptionItem term="Method">
              {record.method === "dashboard"
                ? "On the dashboard"
                : `A new connection, consent ${record.replacedBy ?? ""}`}
            </DescriptionItem>
            <DescriptionItem term="Consents ended">
              {record.ended.includes("collection")
                ? "The collection consent and the use consent"
                : "The use consent"}
            </DescriptionItem>
          </>
        ),
      };
    case "consent_expired":
      return { name: "The consent expired" };
    case "data_deleted":
      return { name: "We deleted your collected data" };
    case "notification_sent":
      return {
        name: "We sent you an email",
        items: (
          <DescriptionItem term="Email">{notifications[record.notificationKind]}</DescriptionItem>
        ),
      };
    default:
      // A new kind of record fails the type check here until the page shows it.
      return record satisfies never;
  }
}

// The records of rule 9.3(2) that the brand does not keep, with "None" and the reason (DR-1329 to DR-1331).
function NoContent({ records }: { records: NoContentRecord[] }) {
  const heading = useId();

  return (
    <section aria-labelledby={heading} className="records-consent">
      <h2 id={heading}>Records that we do not keep</h2>
      <ul>
        {records.map((record) => (
          <li key={record.record}>
            {record.record} (rule 9.3(2)({record.paragraphs.join(") and (")})): {record.content}.{" "}
            {record.reason}
            {record.link && (
              <>
                {" "}
                <a href={record.link}>{record.link}</a>
              </>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
