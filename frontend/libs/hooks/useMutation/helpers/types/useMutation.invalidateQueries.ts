import type { QueryClient, QueryKey } from "@tanstack/react-query";

export type InvalidateMutationQueries = (queryClient: QueryClient, queryKeys: readonly QueryKey[]) => Promise<void>;
