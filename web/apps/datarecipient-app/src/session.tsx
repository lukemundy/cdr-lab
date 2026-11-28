import { ProblemError } from "@cdr-lab/web-platform/problem";
import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { type QueryClient, useQuery, useQueryClient } from "@tanstack/react-query";
import { Navigate } from "@tanstack/react-router";
import { type ReactNode, useEffect } from "react";

import { readMemberDetails, readSession, sessionEndedType } from "./api/client";

export const sessionKey = ["session"];

// The API gives 403 with no valid session, so the query does not try again (createQueryClient).
export function useSession() {
  return useQuery({ queryKey: sessionKey, queryFn: ({ signal }) => readSession(signal) });
}

// The data recipient gives a problem type of its own when the session of the browser ended.
export function isSessionEnded(error: unknown): boolean {
  return (
    error instanceof ProblemError &&
    "type" in error.problem &&
    error.problem.type === sessionEndedType
  );
}

// The session-ended response expires the cookie, so a later read of the session cannot tell the sign-in page
// why the session ended.
const sessionEndedKey = ["session-ended"];

export function recordSessionEnded(queryClient: QueryClient, error: unknown) {
  if (isSessionEnded(error)) queryClient.setQueryData(sessionEndedKey, true);
}

export function clearSessionEnded(queryClient: QueryClient) {
  queryClient.setQueryData(sessionEndedKey, false);
}

export function useSessionEndedRecord(): boolean {
  const record = useQuery({
    queryKey: sessionEndedKey,
    queryFn: () => false,
    staleTime: Infinity,
    gcTime: Infinity,
  });
  return record.data ?? false;
}

export const memberDetailsKey = ["member-details"];

// The data is null when the member has not given the member details.
export function useMemberDetails() {
  return useQuery({
    queryKey: memberDetailsKey,
    queryFn: ({ signal }) => readMemberDetails(signal),
  });
}

type SignedInProps = {
  children: ReactNode;
  // False only for the member details page, which the member sees before they give the details.
  needsDetails?: boolean;
};

// A page with the data of a member needs a session. With no valid session, the web app shows the sign-in page
// (services/datarecipient/design/sign-in.md, DR-0412). Until the member gives the member details, the web app shows
// the member details page (services/datarecipient/design/sign-up.md, DR-0321).
export function SignedIn({ children, needsDetails = true }: SignedInProps) {
  const session = useSession();
  const queryClient = useQueryClient();

  useEffect(() => {
    recordSessionEnded(queryClient, session.error);
  }, [queryClient, session.error]);

  if (session.isPending) return <LoadingState label="Loading" />;
  if (session.isError) return <Navigate to="/sign-in" replace />;
  if (!needsDetails) return children;
  return <WithMemberDetails>{children}</WithMemberDetails>;
}

function WithMemberDetails({ children }: { children: ReactNode }) {
  const details = useMemberDetails();
  const queryClient = useQueryClient();

  useEffect(() => {
    recordSessionEnded(queryClient, details.error);
  }, [queryClient, details.error]);

  if (details.isPending) return <LoadingState label="Loading" />;
  if (isSessionEnded(details.error)) return <Navigate to="/sign-in" replace />;
  if (details.isError) {
    return (
      <div className="app-page">
        <ErrorState
          problem={{
            title: "We could not get your details",
            detail: "Try again in a few minutes.",
          }}
        />
      </div>
    );
  }
  if (details.data === null) return <Navigate to="/member-details" replace />;
  return children;
}
