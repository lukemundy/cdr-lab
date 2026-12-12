import { QueryClient } from "@tanstack/react-query";

import { ProblemError } from "./problem";

const maxRetries = 2;

// A request that the API refused gets the same answer again, so only a server or network failure is retried.
export function createQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        retry: (failures, error) =>
          failures < maxRetries && !(error instanceof ProblemError && error.status < 500),
      },
    },
  });
}
