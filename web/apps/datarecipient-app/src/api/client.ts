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
