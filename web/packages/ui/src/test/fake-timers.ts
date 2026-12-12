// expect.element, expect.poll and the actions advance fake timers while they wait, so this wait uses the real setTimeout.
const realSetTimeout = globalThis.setTimeout;
const interval = 50;

export async function waitWithAStoppedClock(check: () => void, timeout = 5000): Promise<void> {
  for (let waited = 0; ; waited += interval) {
    try {
      check();
      return;
    } catch (error) {
      if (waited >= timeout) throw error;
    }
    // oxlint-disable-next-line no-await-in-loop -- each check runs after the wait before it.
    await new Promise((resolve) => realSetTimeout(resolve, interval));
  }
}
