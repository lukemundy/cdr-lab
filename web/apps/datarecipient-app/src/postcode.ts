// The first digits of the postcodes of each state (services/datarecipient/design/sign-up.md, DR-0342). A postcode
// with a different first digit is possibly a mistake, but some postcodes are for places on both sides of a border.
const firstDigits: Readonly<Record<string, string>> = {
  ACT: "02",
  NSW: "1234",
  NT: "0",
  QLD: "49",
  SA: "5",
  TAS: "7",
  VIC: "38",
  WA: "6",
};

// postcodeWarning gives a warning only for a state and a postcode of 4 digits that do not agree.
export function postcodeWarning(state: string, postcode: string): string | undefined {
  const digits = firstDigits[state];
  const value = postcode.trim();
  if (digits === undefined || !/^[0-9]{4}$/.test(value) || digits.includes(value.charAt(0))) {
    return undefined;
  }
  return `Check your postcode. A postcode in ${state} does not usually start with ${value.charAt(0)}. If it is correct, you can save it.`;
}
