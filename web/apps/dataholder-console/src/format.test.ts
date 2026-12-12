import { expect, test } from "vitest";

import { formatBsb, formatDate } from "./format";

test("a date is the day, the month in full and the year, with no change of the day for the time zone", () => {
  // The tests run in Australia/Perth (vitest.config.ts), and the API returns the date in UTC.
  expect(formatDate("2026-10-15")).toBe("15 October 2026");
  expect(formatDate("2026-01-01")).toBe("1 January 2026");
});

// Verifies: DH-1478
test("a BSB is two groups of three digits with a hyphen", () => {
  expect(formatBsb("062000")).toBe("062-000");
});

test("a value that is not a BSB shows as it is", () => {
  expect(formatBsb("06200")).toBe("06200");
  expect(formatBsb("062-000")).toBe("062-000");
});
