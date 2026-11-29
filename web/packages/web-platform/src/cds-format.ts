// The formats of CDS values in a UI, in Australian English (packages/ui/design/content.md). A value that is not in its
// format shows as it is, so that the page never hides data.

const locale = "en-AU";

// A string value keeps each decimal digit (ECMA-402, Intl.NumberFormat v3), so the UI does not convert an amount to a
// number.
const amountFormat = new Intl.NumberFormat(locale, {
  style: "currency",
  currency: "AUD",
  signDisplay: "negative",
});
const signedFormat = new Intl.NumberFormat(locale, {
  style: "currency",
  currency: "AUD",
  signDisplay: "exceptZero",
});

function isDecimal(amount: string): amount is `${number}` {
  return /^-?[0-9]+(\.[0-9]+)?$/.test(amount);
}

export function formatAmount(amount: string): string {
  return isDecimal(amount) ? amountFormat.format(amount) : amount;
}

// The amount of a transaction also has a plus sign for money in.
export function formatSignedAmount(amount: string): string {
  return isDecimal(amount) ? signedFormat.format(amount) : amount;
}

export type ProductCategory =
  | "REGULATED_TRUST_ACCOUNTS"
  | "TERM_DEPOSITS"
  | "TRANS_AND_SAVINGS_ACCOUNTS"
  | "TRAVEL_CARDS"
  | "BUSINESS_LOANS"
  | "BUY_NOW_PAY_LATER"
  | "CRED_AND_CHRG_CARDS"
  | "LEASES"
  | "MARGIN_LOANS"
  | "OVERDRAFTS"
  | "PERS_LOANS"
  | "RESIDENTIAL_MORTGAGES"
  | "TRADE_FINANCE";

// A label in plain language for each category, from the meaning that the CDS gives (CDS: Product Categories). The
// Record type makes the build fail when a category has no label.
export const categoryLabels: Record<ProductCategory, string> = {
  REGULATED_TRUST_ACCOUNTS: "Trust accounts for regulated businesses",
  TERM_DEPOSITS: "Term deposits",
  TRANS_AND_SAVINGS_ACCOUNTS: "Everyday and savings accounts",
  TRAVEL_CARDS: "Travel money cards",
  BUSINESS_LOANS: "Business loans",
  BUY_NOW_PAY_LATER: "Buy now, pay later",
  CRED_AND_CHRG_CARDS: "Credit and charge cards",
  LEASES: "Leases",
  MARGIN_LOANS: "Margin loans",
  OVERDRAFTS: "Overdrafts",
  PERS_LOANS: "Personal and car loans",
  RESIDENTIAL_MORTGAGES: "Home loans",
  TRADE_FINANCE: "Trade finance",
};

function isProductCategory(category: string): category is ProductCategory {
  return Object.hasOwn(categoryLabels, category);
}

// categoryLabel gives the value of the bank for a category that the CDS does not have.
export function categoryLabel(category: string): string {
  return isProductCategory(category) ? categoryLabels[category] : category;
}
