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

// readSession gives true for a valid session, and a ProblemError with 403 for no valid session.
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

// readMemberDetails gives null when the member has not given the member details (404).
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

export async function listBanks(signal: AbortSignal): Promise<Bank[]> {
  const { data, error, response } = await api.GET("/api/banks", { signal });
  if (error) throw new ProblemError(error, response.status);
  return data.banks;
}
