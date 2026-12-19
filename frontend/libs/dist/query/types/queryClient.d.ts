import type { QueryClient } from "@tanstack/react-query";
export interface QueryProviderProps {
    children: React.ReactNode;
    client?: QueryClient;
}
export type CreateQueryClient = () => QueryClient;
