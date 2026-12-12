import { ProblemError } from "@cdr-lab/web-platform/problem";
import createClient from "openapi-fetch";

import type { components, paths } from "./schema.gen";

export type Brand = components["schemas"]["Brand"];

const api = createClient<paths>();

export async function getBrand(signal: AbortSignal) {
  const { data, error, response } = await api.GET("/api/brand", { signal });
  if (error) throw new ProblemError(error, response.status);
  return data;
}

export async function signUp(email: string) {
  const { error, response } = await api.POST("/api/sign-ups", { body: { email } });
  if (error) throw new ProblemError(error, response.status);
}

export async function verifySignUp(token: string, password: string) {
  const { error, response } = await api.POST("/api/sign-ups/verification", {
    body: { token, password },
  });
  if (error) throw new ProblemError(error, response.status);
}

// The type of the 403 for a session cookie whose session ended (pkg/platform/problem/DESIGN.md, PROB-0010).
export const sessionEndedType =
  "https://github.com/lukemundy/cdr-lab/blob/main/pkg/platform/problem/DESIGN.md#prob-0010" as const;

export async function signIn(email: string, password: string) {
  const { error, response } = await api.POST("/api/session", { body: { email, password } });
  if (error) throw new ProblemError(error, response.status);
}

// readSession returns true for a valid session, and throws a ProblemError with 403 for no valid session.
export async function readSession(signal: AbortSignal) {
  const { error, response } = await api.GET("/api/session", { signal });
  if (error) throw new ProblemError(error, response.status);
  return true;
}

export async function signOut() {
  const { error, response } = await api.DELETE("/api/session");
  if (error) throw new ProblemError(error, response.status);
}

export async function requestPasswordReset(email: string) {
  const { error, response } = await api.POST("/api/password-resets", { body: { email } });
  if (error) throw new ProblemError(error, response.status);
}

export async function resetPassword(token: string, password: string) {
  const { error, response } = await api.POST("/api/password-resets/confirmation", {
    body: { token, password },
  });
  if (error) throw new ProblemError(error, response.status);
}

export type MemberDetails = components["schemas"]["MemberDetails"];

// readMemberDetails returns null when the member has not provided the member details (404).
export async function readMemberDetails(signal: AbortSignal): Promise<MemberDetails | null> {
  const { data, error, response } = await api.GET("/api/member-details", { signal });
  if (response.status === 404) return null;
  if (error) throw new ProblemError(error, response.status);
  return data;
}

export async function saveMemberDetails(details: MemberDetails) {
  const { error, response } = await api.PUT("/api/member-details", { body: details });
  if (error) throw new ProblemError(error, response.status);
}

export type Bank = components["schemas"]["Bank"];
export type BankList = components["schemas"]["BankList"];

export async function listBanks(signal: AbortSignal): Promise<BankList> {
  const { data, error, response } = await api.GET("/api/banks", { signal });
  if (error) throw new ProblemError(error, response.status);
  return data;
}

export type ConsentRequest = components["schemas"]["ConsentRequest"];

export async function giveConsent(consent: ConsentRequest): Promise<string> {
  const { data, error, response } = await api.POST("/api/consents", { body: consent });
  if (error) throw new ProblemError(error, response.status);
  return data.consentId;
}

// startAuthorisation returns the URL of the bank's authorisation endpoint.
export async function startAuthorisation(consentId: string): Promise<string> {
  const { data, error, response } = await api.POST("/api/consents/{consentId}/authorisation", {
    params: { path: { consentId } },
  });
  if (error) throw new ProblemError(error, response.status);
  return data.authorisationUrl;
}

export type CallbackResult = components["schemas"]["CallbackResult"];

export async function completeAuthorisation(responseParameter: string): Promise<CallbackResult> {
  const { data, error, response } = await api.POST("/api/authorisation-responses", {
    body: { response: responseParameter },
  });
  if (error) throw new ProblemError(error, response.status);
  return data;
}

export type Connection = components["schemas"]["Connection"];

export async function listConnections(signal: AbortSignal): Promise<Connection[]> {
  const { data, error, response } = await api.GET("/api/connections", { signal });
  if (error) throw new ProblemError(error, response.status);
  return data.connections;
}

export type ConsentSummary = components["schemas"]["ConsentSummary"];
export type DataCluster = components["schemas"]["DataCluster"];

export async function listConsents(signal: AbortSignal): Promise<ConsentSummary[]> {
  const { data, error, response } = await api.GET("/api/consents", { signal });
  if (error) throw new ProblemError(error, response.status);
  return data.consents;
}

export type RecordsCopy = components["schemas"]["RecordsCopy"];
export type RecordsConsent = components["schemas"]["RecordsConsent"];
export type ConsentRecord = components["schemas"]["ConsentRecord"];
export type NoContentRecord = components["schemas"]["NoContentRecord"];

export async function getRecords(signal: AbortSignal): Promise<RecordsCopy> {
  const { data, error, response } = await api.GET("/api/records", { signal });
  if (error) throw new ProblemError(error, response.status);
  return data;
}

export async function withdrawConsent(consentId: string) {
  const { error, response } = await api.POST("/api/consents/{consentId}/withdrawal", {
    params: { path: { consentId } },
  });
  if (error) throw new ProblemError(error, response.status);
}

export type Account = components["schemas"]["Account"];
export type AccountDetail = components["schemas"]["AccountDetail"];
export type Transaction = components["schemas"]["Transaction"];
export type TransactionList = components["schemas"]["TransactionList"];

export async function readAccount(accountId: string, signal: AbortSignal): Promise<AccountDetail> {
  const { data, error, response } = await api.GET("/api/accounts/{accountId}", {
    params: { path: { accountId } },
    signal,
  });
  if (error) throw new ProblemError(error, response.status);
  return data;
}

export async function listTransactions(
  accountId: string,
  page: number,
  signal: AbortSignal,
): Promise<TransactionList> {
  const { data, error, response } = await api.GET("/api/accounts/{accountId}/transactions", {
    params: { path: { accountId }, query: { page } },
    signal,
  });
  if (error) throw new ProblemError(error, response.status);
  return data;
}

export type CollectionRun = components["schemas"]["CollectionRun"];

export async function requestCollectionRun(
  consentId: string,
  full = false,
): Promise<CollectionRun> {
  const { data, error, response } = await api.POST("/api/connections/{consentId}/collection-runs", {
    params: { path: { consentId }, query: full ? { window: "full" } : {} },
  });
  if (error) throw new ProblemError(error, response.status);
  return data;
}
