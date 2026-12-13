// The first digits of each state's postcodes (services/datarecipient/design/sign-up.md, DR-0342). A postcode
// with a different first digit might be a mistake, but some postcodes cover places on both sides of a border.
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

// postcodeWarning warns only when a state and a 4-digit postcode do not agree.
export function postcodeWarning(state: string, postcode: string): string | undefined {
  const digits = firstDigits[state];
  const value = postcode.trim();
  if (digits === undefined || !/^[0-9]{4}$/.test(value) || digits.includes(value.charAt(0))) {
    return undefined;
  }
  return `Check your postcode. Postcodes in ${state} don't usually start with ${value.charAt(0)}. If it's correct, you can still save it.`;
}
