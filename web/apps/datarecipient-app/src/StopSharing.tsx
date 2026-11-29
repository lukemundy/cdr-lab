import { ConfirmationDialog } from "@cdr-lab/ui/confirmation-dialog";
import { ConsumerButton } from "@cdr-lab/ui/consumer-page";
import { ProblemError } from "@cdr-lab/web-platform/problem";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { type ConsentSummary, withdrawConsent } from "./api/client";
import { recordSessionEnded, sessionKey } from "./session";
import { withdrawalConsequences } from "./withdrawal";

// The withdrawal of a consent on the dashboard (services/datarecipient/design/consumer-dashboard.md, DR-1179 to
// DR-1185).
export function StopSharing({ consent }: { consent: ConsentSummary }) {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  // A refused withdrawal loads the consents when the dialog closes, so that the dialog stays while the member reads
  // the refusal (DR-1184).
  const [refused, setRefused] = useState(false);

  async function confirm() {
    try {
      await withdrawConsent(consent.consentId);
    } catch (error) {
      if (!(error instanceof ProblemError)) throw error;
      recordSessionEnded(queryClient, error);
      setRefused(true);
      return error.problem;
    }
    // The home page shows the connections, so it also loads them again.
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["consents"] }),
      queryClient.invalidateQueries({ queryKey: ["connections"] }),
    ]);
    await navigate({
      to: "/data-sharing",
      state: { status: `You stopped sharing your data from ${consent.brandName}.` },
    });
    return undefined;
  }

  function changeOpen(open: boolean) {
    if (open || !refused) return;
    setRefused(false);
    // A read of the session shows the sign-in page when the session ended.
    void queryClient.invalidateQueries({ queryKey: sessionKey });
    void queryClient.invalidateQueries({ queryKey: ["consents"] });
  }

  return (
    <ConfirmationDialog
      trigger={
        <ConsumerButton variant="secondary" render={(props) => <button {...props} type="button" />}>
          Stop sharing
        </ConsumerButton>
      }
      title={`Stop sharing your data from ${consent.brandName}?`}
      action="Stop sharing"
      effects={[...withdrawalConsequences]}
      irreversible
      onConfirm={confirm}
      onOpenChange={changeOpen}
    />
  );
}
