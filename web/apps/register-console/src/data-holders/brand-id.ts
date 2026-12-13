import type { DataHolderBrand } from "../api/client";

export function brandIdOf(brand: DataHolderBrand): string {
  return brand.dataHolderBrandId ?? brand.interimId ?? "";
}
