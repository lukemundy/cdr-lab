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
