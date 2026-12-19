import type { SelectAsyncSearch, SelectPageInfo } from "../../../../../types/select.props";
export interface AsyncSelectOptionsState<TData> {
    requestKey: string;
    items: readonly TData[];
    pageInfo: SelectPageInfo | undefined;
    loading: boolean;
    hasError: boolean;
    hasNext: boolean;
    loadMore: () => void;
}
export interface UseAsyncOptionsInput<TData> {
    enabled: boolean;
    searchText: string;
    loadOptions: SelectAsyncSearch<TData>;
    pageSize: number;
}
