// A text change is a new version in a new file, and this file stays, so the repository keeps the text of each
// version.
export const version = 4;

type Names = { brand: string; bank: string };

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
  why: "We need your transactions to show them in each account. You can connect without them.",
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
      {brand} asks to collect your data from {bank}. {brand} is an accredited data recipient under
      the Consumer Data Right. Its accreditation number is {accreditationNumber}.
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
      collect it once a day, and whenever you ask for new data. The first time, we collect your
      transactions from up to 90 days before you connect.
    </p>
  );
}

export function End({ brand, bank, contactEmail }: Names & { contactEmail: string }) {
  return (
    <>
      <p>
        You can withdraw your consent at any time. Select Stop sharing on the Data sharing page, or
        email {contactEmail}. {brand} then stops collecting your data from {bank}.
      </p>
      <p>
        We delete your data when your consent ends, or when we no longer need it. We do not
        de-identify your data.
      </p>
    </>
  );
}

// Items of the withdrawal dialog, copied here so the text of this version does not change.
export const replacementConsequences = [
  "We delete the accounts, balances and transactions that we collected from the bank within 1 hour.",
  "We tell the bank to stop sharing your data.",
];

export function Replacement({ brand, bank }: Names) {
  return (
    <>
      <p>
        When your new connection to {bank} is complete, {brand} withdraws your consent for the
        connection to {bank} that needs attention. You cannot undo this.
      </p>
      <ul>
        {replacementConsequences.map((consequence) => (
          <li key={consequence}>{consequence}</li>
        ))}
      </ul>
    </>
  );
}
