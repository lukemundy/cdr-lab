import { useQuery } from "@tanstack/react-query";

import { listBanks } from "./api/client";

export const banksKey = ["banks"];

// The list of banks and the brand's accreditation number, for the bank selection and consent pages.
export function useBanks() {
  return useQuery({ queryKey: banksKey, queryFn: ({ signal }) => listBanks(signal) });
}
