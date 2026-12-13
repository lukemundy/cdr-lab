import type { ReactNode } from "react";

import { BrandPhoto } from "./photo";

// The brand's access photo is next to the form on a wide page, and a crop of the photo is above the form on a
// narrow page.
export function AccessLayout({ children }: { children: ReactNode }) {
  return (
    <div className="app-page access">
      <BrandPhoto file="access.webp" className="access-photo" />
      <div className="access-content">{children}</div>
    </div>
  );
}
