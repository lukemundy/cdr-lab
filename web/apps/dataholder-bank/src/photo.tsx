import { useBrand } from "./brand";

// When the brand has no such photo, a shape in the brand colour replaces it, so the site never requests a missing file.
export function BrandPhoto({
  file,
  className,
  eager = false,
}: {
  file: string;
  className?: string;
  eager?: boolean;
}) {
  const { photos } = useBrand();

  if (!photos.includes(file)) {
    return (
      <span data-photo-placeholder className={`photo photo-placeholder ${className ?? ""}`}>
        <img src="/brand/mark.svg" alt="" />
      </span>
    );
  }

  return (
    <img
      className={`photo ${className ?? ""}`}
      src={`/brand/${file}`}
      alt=""
      loading={eager ? "eager" : "lazy"}
      decoding="async"
    />
  );
}
