import { expect, test } from "vitest";

import { effectiveTime, formatDay } from "./format";

test("a date shows as the same day in each time zone", () => {
  expect(formatDay("2026-10-01")).toBe("1 October 2026");
  expect(formatDay("October")).toBe("October");
});

test("the effective time is the posting time, else the execution time", () => {
  const base = {
    accountId: "a",
    transactionId: "t",
    isDetailAvailable: false,
    type: "PAYMENT",
    status: "POSTED",
    description: "Coffee",
    amount: "-4.50",
    reference: "",
  } as const;

  expect(
    effectiveTime({
      ...base,
      postingDateTime: "2026-10-02T00:00:00Z",
      executionDateTime: "2026-10-01T00:00:00Z",
    }),
  ).toBe("2026-10-02T00:00:00Z");
  expect(effectiveTime({ ...base, executionDateTime: "2026-10-01T00:00:00Z" })).toBe(
    "2026-10-01T00:00:00Z",
  );
});
