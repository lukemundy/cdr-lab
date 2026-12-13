import { useQuery } from "@tanstack/react-query";

import { listConsents } from "../api/client";

export const consentsKey = ["consents"];

export function useConsents() {
  return useQuery({ queryKey: consentsKey, queryFn: ({ signal }) => listConsents(signal) });
}
