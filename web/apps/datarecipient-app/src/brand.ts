import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";

import { getBrand, type Brand } from "./api/client";

// Until the data recipient supplies the brand, and when it cannot, the pages say "This app" instead of the brand name,
// and "our contact address" instead of the contact address.
const fallbackName = "This app";
const fallbackContactEmail = "our contact address";
const noPhotos: readonly Brand["photos"][number][] = [];

export function useBrand() {
  const brand = useQuery({
    queryKey: ["brand"],
    queryFn: ({ signal }) => getBrand(signal),
    staleTime: Infinity,
  });
  return {
    name: brand.data?.brandName ?? fallbackName,
    photos: brand.data?.photos ?? noPhotos,
    contactEmail: brand.data?.contactEmail ?? fallbackContactEmail,
  };
}

export function usePageTitle(page: string) {
  const { name } = useBrand();
  useEffect(() => {
    document.title = `${page} - ${name}`;
  }, [page, name]);
}
