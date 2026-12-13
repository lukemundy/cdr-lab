import type { Brand } from "./api/client";
import { useBrand } from "./brand";

// When the brand has no such photo, a shape in the brand colour replaces it, so the app never requests a missing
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
