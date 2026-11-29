// The consequences of a withdrawal of a consent, in the words of the brand. The withdrawal dialog and the CDR policy
// give the same list (services/datarecipient/design/consumer-dashboard.md, DR-1180; web-app.md, DR-1208).
export const withdrawalConsequences = [
  "We stop the collection of data from the bank at once.",
  "We delete the accounts, the balances and the transactions that we collected from the bank, within 1 hour.",
  "We tell the bank to stop the sharing.",
  "To see the accounts again, connect the bank again with a new consent.",
] as const;
