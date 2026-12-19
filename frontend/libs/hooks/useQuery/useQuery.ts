import { useQuery as useTanStackQuery } from "@tanstack/react-query";
import type { QueryOptions } from "../../query/types/queryOptions";
import type { UseQuery } from "../types/useQuery";

export const useQuery: UseQuery = <Data, ErrorType = Error>(options: QueryOptions<Data>) => useTanStackQuery<Data, ErrorType>({
  queryKey: options.key,
  queryFn: ({ signal }) => options.query({ signal }),
  ...(options.enabled === undefined ? {} : { enabled: options.enabled }),
  ...(options.staleTime === undefined ? {} : { staleTime: options.staleTime }),
});
