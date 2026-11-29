import { Checkbox } from "@cdr-lab/ui/checkbox";
import { Form, type FormRefusal } from "@cdr-lab/ui/form";
import { RadioGroup } from "@cdr-lab/ui/radio-group";
import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { refusalOf } from "@cdr-lab/web-platform/problem";
import { Link, useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { type Bank, giveConsent } from "./api/client";
import { BankLogo } from "./BankSelectionPage";
import { useBanks } from "./banks";
import { useBrand, usePageTitle } from "./brand";
import * as text from "./consent/v3";

const day = 24 * 60 * 60 * 1000;

// No timeZone: the date is in the time zone of the browser (web/packages/ui/design/content.md, UI-0147).
const dateFormat = new Intl.DateTimeFormat("en-AU", {
  day: "numeric",
  month: "long",
  year: "numeric",
});

type ConsentPageProps = { bankBrandId: string; replaces?: string | undefined };

// The consent page of a bank (services/datarecipient/design/consent.md, DR-0804 to DR-0823). No sharing period and no
// optional data cluster is selected when the page opens. From the offer to connect a bank again, the consent replaces
// the connection that needs attention, and the page says so before "I agree"
// (services/datarecipient/design/authorisation.md, DR-0919, DR-0921 and DR-1204).
export function ConsentPage({ bankBrandId, replaces }: ConsentPageProps) {
  usePageTitle("Your consent");
  const banks = useBanks();

  if (banks.isPending) return <LoadingState label="Loading" />;
  const bank = banks.data?.banks.find((b) => b.bankBrandId === bankBrandId);
  if (banks.isError || !bank) {
    return (
      <div className="app-page">
        <ErrorState
          problem={{
            title: "We cannot connect this bank",
            detail: "Select a bank on the bank selection page.",
          }}
        />
        <p>
          <Link to="/connect">Select a bank</Link>
        </p>
      </div>
    );
  }
  return (
    <ConsentForm
      bank={bank}
      accreditationNumber={banks.data.accreditationNumber}
      replaces={replaces}
    />
  );
}

type ConsentFormProps = {
  bank: Bank;
  accreditationNumber: string;
  replaces: string | undefined;
};

function ConsentForm({ bank, accreditationNumber, replaces }: ConsentFormProps) {
  const { name, contactEmail } = useBrand();
  const navigate = useNavigate();
  const [expires, setExpires] = useState<string>();

  async function submit(data: FormData): Promise<FormRefusal | undefined> {
    try {
      const consentId = await giveConsent({
        bankBrandId: bank.bankBrandId,
        transactions: data.get("transactions") === "on",
        sharingPeriodDays: Number(data.get("sharingPeriodDays") ?? 0),
        consentVersion: text.version,
        ...(replaces && { replacesConsentId: replaces }),
      });
      await navigate({
        to: "/connect/$bankBrandId/notice/$consentId",
        params: { bankBrandId: bank.bankBrandId, consentId },
      });
    } catch (error) {
      return refusalOf(error);
    }
    return undefined;
  }

  return (
    <div className="app-page consent-page">
      <h1>Connect {bank.brandName}</h1>
      <div className="consent-bank">
        <BankLogo bank={bank} />
        <text.Request
          brand={name}
          bank={bank.brandName}
          accreditationNumber={accreditationNumber}
        />
      </div>
      <Form
        label="Your consent"
        submitLabel="I agree"
        cancel={<Link to="/home" />}
        onSubmit={submit}
      >
        {replaces && (
          <section aria-labelledby="consent-replacement">
            <h2 id="consent-replacement">Your connection that needs attention</h2>
            <text.Replacement brand={name} bank={bank.brandName} />
          </section>
        )}
        <section aria-labelledby="consent-data">
          <h2 id="consent-data">The data that we collect</h2>
          <h3>{text.accountCluster.title}</h3>
          <ul>
            {text.accountCluster.permissions.map((p) => (
              <li key={p}>{p}</li>
            ))}
          </ul>
          <p>{text.accountCluster.why} We cannot connect your bank without this data.</p>
          <Checkbox
            label={text.transactionCluster.title}
            name="transactions"
            description={
              <>
                {text.transactionCluster.permissions.join("; ")}. {text.transactionCluster.why}
              </>
            }
          />
        </section>
        <section aria-labelledby="consent-use">
          <h2 id="consent-use">How we use your data</h2>
          <text.Use brand={name} />
        </section>
        <section aria-labelledby="consent-period">
          <h2 id="consent-period">How long we collect your data</h2>
          <text.PeriodReason />
          <RadioGroup
            label="Sharing period"
            name="sharingPeriodDays"
            options={text.sharingPeriods.map((p) => ({ value: String(p.days), label: p.label }))}
            onChange={(event) =>
              setExpires(
                dateFormat.format(new Date(Date.now() + Number(event.currentTarget.value) * day)),
              )
            }
          />
          {expires && <p>Your consent expires on {expires}.</p>}
        </section>
        <section aria-labelledby="consent-end">
          <h2 id="consent-end">How to stop the sharing</h2>
          <text.End brand={name} bank={bank.brandName} contactEmail={contactEmail} />
        </section>
      </Form>
    </div>
  );
}
