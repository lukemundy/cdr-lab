import type { Brand } from "./api/client";
import { useBrand } from "./brand";

// With no such photo in the brand, a shape in the brand colour is in its place, so the app never asks for a missing
// file.
export function BrandPhoto({
  file,
  className,
}: {
  file: Brand["photos"][number];
  className?: string;
}) {
  const { photos } = useBrand();

  if (!photos.includes(file)) {
    return (
      <span data-photo-placeholder className={`photo photo-placeholder ${className ?? ""}`}>
        <img src="/brand/mark.svg" alt="" />
      </span>
    );
  }

  // The photo is decoration: the text next to it says what the app does.
  return (
    <img className={`photo ${className ?? ""}`} src={`/brand/${file}`} alt="" decoding="async" />
  );
}
