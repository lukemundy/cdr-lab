import { useQuery } from "@tanstack/react-query";

import { listBanks } from "./api/client";

export const banksKey = ["banks"];

export function useBanks() {
  return useQuery({ queryKey: banksKey, queryFn: ({ signal }) => listBanks(signal) });
}
