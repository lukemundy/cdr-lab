import { ConsumerButton } from "@cdr-lab/ui/consumer-page";
import { LoadingState } from "@cdr-lab/ui/states";
import { ProblemError } from "@cdr-lab/web-platform/problem";
import { Link, Navigate, useNavigate } from "@tanstack/react-router";
import { useEffect, useRef, useState } from "react";

import { type CallbackResult, completeAuthorisation } from "./api/client";
import { useBanks } from "./banks";
import { useBrand, usePageTitle } from "./brand";

type Outcome = CallbackResult | "notValid" | "noSession" | "error";

// The redirect URI page. It posts the bank's response to the API once, and removes the query from the page
// address (services/datarecipient/design/authorisation.md, DR-0906). It shows a page for each outcome
// of the flow (DR-0952).
export function CallbackPage({ response }: { response: string | undefined }) {
  usePageTitle("Connect a bank");
  // The page removes the response from its address, so the first value is the bank's response.
  const [sentResponse] = useState(response);
  const [result, setResult] = useState<Outcome>();
  const sent = useRef(false);
  const navigate = useNavigate();

  useEffect(() => {
    if (sent.current) return;
    sent.current = true;
    void navigate({ to: "/connect/callback", search: {}, replace: true });
    if (!sentResponse) return;
    completeAuthorisation(sentResponse).then(setResult, (error: unknown) => {
      if (error instanceof ProblemError && error.status === 400) setResult("notValid");
      else if (error instanceof ProblemError && error.status === 403) setResult("noSession");
      else setResult("error");
    });
  }, [sentResponse, navigate]);

  const outcome: Outcome | undefined = sentResponse ? result : "notValid";

  if (outcome === undefined) return <LoadingState label="Connecting your bank" />;
  if (outcome === "noSession") return <Navigate to="/sign-in" replace />;
  if (typeof outcome === "object" && outcome.outcome === "connected") {
    return <Navigate to="/home" search={{ connected: outcome.bankBrandId }} replace />;
  }
  return <OutcomePage outcome={outcome} />;
}

function OutcomePage({ outcome }: { outcome: Exclude<Outcome, "noSession"> }) {
  const { name } = useBrand();
  const banks = useBanks();
  const bankBrandId = typeof outcome === "object" ? outcome.bankBrandId : undefined;
  const bank =
    banks.data?.banks.find((b) => b.bankBrandId === bankBrandId)?.brandName ?? "your bank";

  const page = {
    connected: {
      title: `You connected ${bank}`,
      detail: `${name} is getting your data.`,
    },
    cancelled: {
      title: `You cancelled at ${bank}`,
      detail: `${name} hasn't collected any data from ${bank}.`,
    },
    notAuthorised: {
      title: `${bank} didn't authorise the sharing`,
      detail: `${name} hasn't collected any data from ${bank}.`,
    },
    failed: {
      title: `We couldn't connect ${bank}`,
      detail: `${name} hasn't collected any data from ${bank}. You can try again.`,
    },
    notValid: {
      title: "This link does not work",
      detail:
        "It isn't valid, has already been used or is older than 30 minutes. Connect your bank again.",
    },
    error: {
      title: `We couldn't connect ${bank}`,
      detail: "Try again in a few minutes.",
    },
  }[typeof outcome === "object" ? outcome.outcome : outcome];

  return (
    <div className="app-page">
      <h1>{page.title}</h1>
      <p>{page.detail}</p>
      <ConsumerButton render={<Link to="/home" />}>View your banks</ConsumerButton>
    </div>
  );
}
