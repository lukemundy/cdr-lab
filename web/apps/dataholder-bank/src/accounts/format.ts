import type { Transaction } from "../api/client";

// A value that does not match its format shows as it is, so the page never hides data.

const locale = "en-AU";

// A CDS DateString is a date, not an instant, so it is formatted in UTC.
const day = new Intl.DateTimeFormat(locale, {
  day: "numeric",
  month: "long",
  year: "numeric",
  timeZone: "UTC",
});

export function formatDay(date: string): string {
  return /^\d{4}-\d{2}-\d{2}$/.test(date) ? day.format(new Date(`${date}T00:00:00Z`)) : date;
}

export function effectiveTime(transaction: Transaction): string | undefined {
  return transaction.postingDateTime ?? transaction.executionDateTime;
}
