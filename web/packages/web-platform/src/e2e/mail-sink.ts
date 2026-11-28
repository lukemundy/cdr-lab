import { requiredEnv } from "./dataholder-lab";

export type SinkEmail = { subject: string; text: string };

async function getJSON(path: string): Promise<unknown> {
  const response = await fetch(new URL(path, requiredEnv("MAIL_SINK_URL")));
  if (!response.ok) throw new Error(`The mail sink refused ${path}: ${response.status}`);
  return response.json();
}

function field(value: unknown, name: string): unknown {
  return typeof value === "object" && value !== null ? Reflect.get(value, name) : undefined;
}

function text(value: unknown, name: string): string {
  const got = field(value, name);
  if (typeof got !== "string") throw new Error(`The mail sink gave no ${name}.`);
  return got;
}

// The IDs of the emails to the address, with the newest first (Mailpit search API).
async function search(to: string): Promise<string[]> {
  const messages = field(
    await getJSON(`/api/v1/search?${new URLSearchParams({ query: `to:"${to}"` })}`),
    "messages",
  );
  if (!Array.isArray(messages)) throw new Error("The mail sink gave no messages.");
  return messages.map((message: unknown) => text(message, "ID"));
}

async function read(id: string): Promise<SinkEmail> {
  const message = await getJSON(`/api/v1/message/${encodeURIComponent(id)}`);
  return { subject: text(message, "Subject"), text: text(message, "Text") };
}

// waitForEmails waits until the mail sink of the lab (Mailpit) has count emails to the address, and gives them with
// the newest first. Each test uses its own address, so that it finds only its own emails.
export async function waitForEmails(
  to: string,
  count = 1,
  end = Date.now() + 15_000,
): Promise<SinkEmail[]> {
  const ids = await search(to);
  if (ids.length >= count) return Promise.all(ids.map(read));
  if (Date.now() > end)
    throw new Error(`The mail sink has ${ids.length} emails to the address, not ${count}.`);
  await new Promise((resolve) => setTimeout(resolve, 250));
  return waitForEmails(to, count, end);
}
