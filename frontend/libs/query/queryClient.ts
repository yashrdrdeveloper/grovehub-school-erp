import { QueryClient } from "@tanstack/react-query";
import type { CreateQueryClient } from "./types/queryClient";

export const createQueryClient: CreateQueryClient = () => new QueryClient({
  defaultOptions: {
    queries: { refetchOnWindowFocus: false, staleTime: 30_000 },
    mutations: { retry: false },
  },
});
