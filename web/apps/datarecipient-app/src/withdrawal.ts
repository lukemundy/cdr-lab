const deletion =
  "We delete the accounts, the balances and the transactions that we collected from the bank, within 1 hour.";
const connectAgain = "To see the accounts again, connect the bank again with a new consent.";

// The consequences of a withdrawal of a consent, in the words of the brand. The withdrawal dialog and the CDR policy
// give the same list (services/datarecipient/design/consumer-dashboard.md, DR-1180; web-app.md, DR-1208).
export const withdrawalConsequences = [
  "We stop the collection of data from the bank at once.",
  deletion,
  "We tell the bank to stop the sharing.",
  connectAgain,
] as const;

// After a notice of the bank, a withdrawal only deletes the data (consumer-dashboard.md, DR-1256).
export const deletionConsequences = [deletion, connectAgain] as const;
