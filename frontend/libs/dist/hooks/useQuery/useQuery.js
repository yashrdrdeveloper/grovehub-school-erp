import { useQuery as useTanStackQuery } from "@tanstack/react-query";
export const useQuery = (options) => {
    const { enabled = true, key, query, staleTime = 0 } = options;
    return useTanStackQuery({
        queryKey: key,
        queryFn: ({ signal }) => query({ signal }),
        enabled,
        staleTime,
    });
};
