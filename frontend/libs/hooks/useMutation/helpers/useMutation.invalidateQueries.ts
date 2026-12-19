import _map from "lodash/map";
import type { QueryClient, QueryKey } from "@tanstack/react-query";
import type { InvalidateMutationQueries } from "./types/useMutation.invalidateQueries";

export const invalidateMutationQueries: InvalidateMutationQueries = async (queryClient: QueryClient, queryKeys: readonly QueryKey[]) => {
  await Promise.all(_map(queryKeys, (queryKey) => queryClient.invalidateQueries({ queryKey })));
};
