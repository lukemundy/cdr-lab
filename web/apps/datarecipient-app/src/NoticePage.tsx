import { ConsumerButton } from "@cdr-lab/ui/consumer-page";
import { ErrorState } from "@cdr-lab/ui/states";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { startAuthorisation } from "./api/client";
import { useBanks } from "./banks";
import { useBrand, usePageTitle } from "./brand";
import { browser } from "./navigation";

type NoticeProps = { bankBrandId: string; consentId: string };

// The redirection notice, before the browser goes to the bank (services/datarecipient/design/consent.md, DR-0824 to
// DR-0826). The data recipient pushes the request only when the member continues, so it does not expire while
// the member reads (DR-0855).
export function NoticePage({ bankBrandId, consentId }: NoticeProps) {
  usePageTitle("Go to your bank");
  const { name } = useBrand();
  const banks = useBanks();
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  const bank =
    banks.data?.banks.find((b) => b.bankBrandId === bankBrandId)?.brandName ?? "your bank";

  async function go() {
    setBusy(true);
    setFailed(false);
    try {
      browser.open(await startAuthorisation(consentId));
    } catch {
      setFailed(true);
      setBusy(false);
    }
  }

  return (
    <div className="app-page">
      <h1>We&apos;re sending you to {bank}</h1>
      <p>
        At {bank}, you confirm your identity with a one-time password that {bank} sends you. {bank}{" "}
        doesn&apos;t ask for your password. Then you choose which accounts {name} can see.
      </p>
      {failed && (
        <ErrorState
          problem={{
            title: `We can't connect ${bank} right now`,
            detail: "Try again later. We haven't collected any data.",
          }}
        />
      )}
      {failed ? (
        <ConsumerButton render={<Link to="/home" />}>View your banks</ConsumerButton>
      ) : (
        <div className="landing-actions">
          <ConsumerButton
            render={(props) => (
              <button {...props} type="button" onClick={() => void go()} disabled={busy} />
            )}
          >
            Continue to {bank}
          </ConsumerButton>
          <Link to="/home">Cancel</Link>
        </div>
      )}
    </div>
  );
}
