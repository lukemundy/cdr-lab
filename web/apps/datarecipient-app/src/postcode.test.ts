import { expect, test } from "vitest";

import { postcodeWarning } from "./postcode";

// Verifies: DR-0342
test.each([
  ["ACT", ["0200", "2600"], ["3000"]],
  ["NSW", ["1001", "2000", "3644", "4380"], ["5000", "0800"]],
  ["NT", ["0800"], ["2000"]],
  ["QLD", ["4000", "9726"], ["2000"]],
  ["SA", ["5000"], ["6000"]],
  ["TAS", ["7000"], ["3000"]],
  ["VIC", ["3000", "8001"], ["2000"]],
  ["WA", ["6000"], ["5000"]],
])(
  "a postcode in %s that does not start with a first digit of the state gives a warning",
  (state, agree, disagree) => {
    for (const postcode of agree) expect(postcodeWarning(state, postcode)).toBeUndefined();
    for (const postcode of disagree) {
      expect(postcodeWarning(state, postcode)).toBe(
        `Check your postcode. Postcodes in ${state} don't usually start with ${postcode.charAt(0)}. If it's correct, you can still save it.`,
      );
    }
  },
);

test("no state, an unknown state or a postcode that is not 4 digits gives no warning", () => {
  expect(postcodeWarning("", "3000")).toBeUndefined();
  expect(postcodeWarning("XX", "3000")).toBeUndefined();
  expect(postcodeWarning("NSW", "300")).toBeUndefined();
  expect(postcodeWarning("NSW", "")).toBeUndefined();
});
