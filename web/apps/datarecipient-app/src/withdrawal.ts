const deletion =
  "We delete the accounts, the balances and the transactions that we collected from the bank, within 1 hour.";
const connectAgain = "To see the accounts again, connect the bank again with a new consent.";

// The withdrawal dialog and the CDR policy show the same list.
export const withdrawalConsequences = [
  "We stop the collection of data from the bank at once.",
  deletion,
  "We tell the bank to stop the sharing.",
  connectAgain,
] as const;

// After a notice from the bank, a withdrawal only deletes the data.
export const deletionConsequences = [deletion, connectAgain] as const;
