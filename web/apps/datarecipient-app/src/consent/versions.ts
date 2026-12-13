import * as v1 from "./v1";
import * as v2 from "./v2";
import * as v3 from "./v3";
import * as v4 from "./v4";

type DashboardText = Pick<
  typeof v4,
  "accountCluster" | "transactionCluster" | "sharingPeriods" | "Use"
>;

// The dashboard shows the words of the version that the member agreed to.
const versions: Record<number, DashboardText> = { 1: v1, 2: v2, 3: v3, 4: v4 };

// The consent text of a version that the web app does not have is the current text.
export function consentText(version: number): DashboardText {
  return versions[version] ?? v4;
}
