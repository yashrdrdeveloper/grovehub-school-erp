import { useQuery as useTanStackQuery } from "@tanstack/react-query";
import type { QueryOptions } from "../../providers/queryProvider/types/queryOptions";
import type { UseQuery } from "./types/useQuery";

export const useQuery: UseQuery = <Data, ErrorType = Error>(options: QueryOptions<Data>) => {
  const { enabled = true, key, query, staleTime = 0 } = options;

  return useTanStackQuery<Data, ErrorType>({
    queryKey: key,
    queryFn: ({ signal }) => query({ signal }),
    enabled,
    staleTime,
  });
};
