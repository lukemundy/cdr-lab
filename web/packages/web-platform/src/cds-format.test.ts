import { describe, expect, test } from "vitest";

import { categoryLabel, formatAmount, formatSignedAmount } from "./cds-format";

// Verifies: DH-1477, UI-0157, UI-0158, DR-1113
describe("an amount has its sign, the dollar sign, the group separators and 2 decimal digits", () => {
  test.each([
    ["2500.00", "$2,500.00"],
    ["1234.5", "$1,234.50"],
    ["10", "$10.00"],
    ["-4.50", "-$4.50"],
    ["0.00", "$0.00"],
    ["-0.00", "$0.00"],
    ["9999999999999999.99", "$9,999,999,999,999,999.99"],
    ["1e3", "1e3"],
    ["not an amount", "not an amount"],
  ])("%s shows as %s", (amount, want) => {
    expect(formatAmount(amount)).toBe(want);
  });
});

// Verifies: DH-2206, DR-1110, DR-1113
describe("an amount of a transaction shows its sign", () => {
  test.each([
    ["-12.00", "-$12.00"],
    ["1200.00", "+$1,200.00"],
    ["0.00", "$0.00"],
    ["12345678901234567.89", "+$12,345,678,901,234,567.89"],
    ["not an amount", "not an amount"],
  ])("%s shows as %s", (amount, want) => {
    expect(formatSignedAmount(amount)).toBe(want);
  });
});

// Verifies: DR-1104
test("a category has its label, and a category that the CDS does not have shows as it is", () => {
  expect(categoryLabel("TRANS_AND_SAVINGS_ACCOUNTS")).toBe("Everyday and savings accounts");
  expect(categoryLabel("NEW_CATEGORY")).toBe("NEW_CATEGORY");
  expect(categoryLabel("toString")).toBe("toString");
});
