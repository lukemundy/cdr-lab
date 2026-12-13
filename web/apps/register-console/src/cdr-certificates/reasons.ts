import type { RevocationReason } from "../api/client";

// The operator interface reasons in words (services/register/design/operator-console-actions.md).
export const reasonWords = {
  unspecified: "Unspecified",
  keyCompromise: "Key compromise",
  affiliationChanged: "Affiliation changed",
  superseded: "Superseded",
  cessationOfOperation: "Cessation of operation",
  privilegeWithdrawn: "Privilege withdrawn",
} as const satisfies Record<RevocationReason, string>;
