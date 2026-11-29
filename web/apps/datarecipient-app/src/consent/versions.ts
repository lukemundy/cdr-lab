import * as v1 from "./v1";
import * as v2 from "./v2";
import * as v3 from "./v3";

type DashboardText = Pick<
  typeof v3,
  "accountCluster" | "transactionCluster" | "sharingPeriods" | "Use"
>;

// The text of each version of the consent page, so that the dashboard shows the words that the member agreed to
// (services/datarecipient/design/consumer-dashboard.md, DR-1168 and DR-1169).
const versions: Record<number, DashboardText> = { 1: v1, 2: v2, 3: v3 };

// The consent text of a version that the web app does not have is the current text.
export function consentText(version: number): DashboardText {
  return versions[version] ?? v3;
}
