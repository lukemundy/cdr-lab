// Version 3 of the text of the consent page. A change of the text is a new version in a new file, and this file stays,
// so that the repository keeps the text of each version (services/datarecipient/design/consent.md, DR-0832).
export const version = 3;

type Names = { brand: string; bank: string };

// The data clusters and the permissions in the words of the CDS Banking Language (DR-0806 to DR-0808).
export const accountCluster = {
  title: "Account name, type and balance",
  permissions: ["Name of account", "Type of account", "Account balance"],
  why: "We need your account names, types and balances to show your accounts.",
};

export const transactionCluster = {
  title: "Transaction details",
  permissions: [
    "Incoming and outgoing transactions",
    "Amounts",
    "Dates",
    "Descriptions of transactions",
    "Who you have sent money to and received money from",
  ],
  why: "We need your transactions to show the transactions of each account. You can connect without them.",
};

export const sharingPeriods = [
  { days: 30, label: "1 month (30 days)" },
  { days: 90, label: "3 months (90 days)" },
  { days: 180, label: "6 months (180 days)" },
  { days: 365, label: "12 months (365 days)" },
];

export function Request({
  brand,
  bank,
  accreditationNumber,
}: Names & { accreditationNumber: string }) {
  return (
    <p>
      {brand} asks to collect your data from {bank}. {brand} is an accredited data recipient of the
      Consumer Data Right, with the accreditation number {accreditationNumber}.
    </p>
  );
}

export function Use({ brand }: Pick<Names, "brand">) {
  return (
    <p>
      We use your data only to show your accounts, balances and transactions to you in {brand}. We
      do not use it for any other purpose.
    </p>
  );
}

export function PeriodReason() {
  return (
    <p>
      We collect your data for the period that you select, so that your accounts stay up to date. We
      collect it one time each day, and also when you ask for new data. The first time, we collect
      the transactions of up to 90 days before you connect.
    </p>
  );
}

export function End({ brand, bank, contactEmail }: Names & { contactEmail: string }) {
  return (
    <>
      <p>
        You can withdraw your consent at any time. Select Stop sharing on the Data sharing page, or
        send an email to {contactEmail}. Then {brand} collects no more data from {bank}.
      </p>
      <p>
        When your consent ends, or when we no longer need your data, we delete it. We do not
        de-identify your data.
      </p>
    </>
  );
}

// Items of the withdrawal dialog, copied here so that the text of this version does not change (DR-1204, DR-0832).
export const replacementConsequences = [
  "We delete the accounts, the balances and the transactions that we collected from the bank, within 1 hour.",
  "We tell the bank to stop the sharing.",
];

export function Replacement({ brand, bank }: Names) {
  return (
    <>
      <p>
        When the new connection to {bank} completes, {brand} withdraws your consent of the
        connection to {bank} that needs attention. You cannot reverse this.
      </p>
      <ul>
        {replacementConsequences.map((consequence) => (
          <li key={consequence}>{consequence}</li>
        ))}
      </ul>
    </>
  );
}
