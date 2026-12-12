import type { ReactNode } from "react";

import { BrandPhoto } from "./photo";

// The layout of the sign-up, sign-in and password reset pages: the brand's access photo next to the form
// on a wide page, and a crop of the photo above the form on a narrow page (services/datarecipient/design/web-app.md,
// DR-0229).
export function AccessLayout({ children }: { children: ReactNode }) {
  return (
    <div className="app-page access">
      <BrandPhoto file="access.webp" className="access-photo" />
      <div className="access-content">{children}</div>
    </div>
  );
}
