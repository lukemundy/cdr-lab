import { useQuery } from "@tanstack/react-query";

import { listBanks } from "./api/client";

export const banksKey = ["banks"];

// The list of banks and the accreditation number of the brand, for the bank selection and the consent pages.
export function useBanks() {
  return useQuery({ queryKey: banksKey, queryFn: ({ signal }) => listBanks(signal) });
}
