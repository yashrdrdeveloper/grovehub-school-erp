export type QueryKey = readonly unknown[];
export interface QueryFunctionContext {
    signal: AbortSignal;
}
export interface QueryOptions<Data> {
    key: QueryKey;
    query: (context: QueryFunctionContext) => Promise<Data>;
    enabled?: boolean;
    staleTime?: number;
}
export interface MutationOptions<Data, Variables> {
    mutation: (variables: Variables) => Promise<Data>;
    invalidate?: readonly QueryKey[];
}
