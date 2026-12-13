const deletion =
  "We delete the accounts, balances and transactions that we collected from the bank within 1 hour.";
const connectAgain = "To see these accounts again, connect to the bank with a new consent.";

// The withdrawal dialog and the CDR policy show the same list.
export const withdrawalConsequences = [
  "We stop collecting data from the bank straight away.",
  deletion,
  "We tell the bank to stop sharing your data.",
  connectAgain,
] as const;

// After a notice from the bank, a withdrawal only deletes the data.
export const deletionConsequences = [deletion, connectAgain] as const;
