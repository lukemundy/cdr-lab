import type { components } from "../api/schema.gen";

type Schemas = components["schemas"];

// The Record types fail the build when a value has no label.

export const openStatusLabels: Record<Schemas["OpenStatus"], string> = {
  OPEN: "Open",
  CLOSED: "Closed",
};

export const transactionTypeLabels: Record<Schemas["TransactionType"], string> = {
  DIRECT_DEBIT: "Direct debit",
  FEE: "Fee",
  INTEREST_CHARGED: "Interest charged",
  INTEREST_PAID: "Interest paid",
  OTHER: "Other",
  PAYMENT: "Payment",
  TRANSFER_INCOMING: "Money in",
  TRANSFER_OUTGOING: "Money out",
};

export const transactionStatusLabels: Record<Schemas["TransactionStatus"], string> = {
  PENDING: "Pending",
  POSTED: "Completed",
};
