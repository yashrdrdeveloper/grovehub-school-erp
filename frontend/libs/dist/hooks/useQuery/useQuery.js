import { useQuery as useTanStackQuery } from "@tanstack/react-query";
export const useQuery = (options) => useTanStackQuery({
    queryKey: options.key,
    queryFn: ({ signal }) => options.query({ signal }),
    ...(options.enabled === undefined ? {} : { enabled: options.enabled }),
    ...(options.staleTime === undefined ? {} : { staleTime: options.staleTime }),
});
