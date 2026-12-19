import type React from "react";
import type { SELECT_RENDER_TYPE } from "../constants/select.renderType";
import type { SELECT_TYPE } from "../constants/select.type";
export interface SelectOption<TValue = string, TData = unknown> {
    value: TValue;
    label: string;
    data?: TData;
    group?: string;
    disabled?: boolean;
}
export interface SelectFieldOptionMapper<TData, TValue> {
    value: (data: TData) => TValue;
    label: (data: TData) => string;
    group?: (data: TData) => string | undefined;
    disabled?: (data: TData) => boolean;
}
export interface SelectItemRendererProps<TData, TValue> {
    option: SelectOption<TValue, TData>;
    selected: boolean;
    data: TData | undefined;
    value: TValue;
    label: string;
    disabled: boolean;
}
export interface SelectPageRequest {
    pageNumber: number;
    rowSize: number;
    cursor?: string;
}
export interface SelectPageInfo {
    rows?: number;
    pageNumber?: number;
    rowSize?: number;
    totalRecords?: number;
    totalPages?: number;
    hasPrevious?: boolean;
    nextCursor?: string;
    hasNext: boolean;
}
export interface SelectAsyncSearchRequest {
    searchText: string;
    pageInfo: SelectPageRequest;
}
export interface SelectAsyncSearchResponse<TData> {
    items: readonly TData[];
    pageInfo: SelectPageInfo;
}
export type SelectAsyncSearch<TData> = (request: SelectAsyncSearchRequest) => Promise<SelectAsyncSearchResponse<TData>>;
export interface SelectCommonProps<TData, TValue> {
    label: string;
    id?: string | undefined;
    name?: string | undefined;
    className?: string | undefined;
    disabled?: boolean | undefined;
    required?: boolean | undefined;
    invalid?: boolean | undefined;
    "aria-describedby"?: string | undefined;
    "aria-invalid"?: boolean | "true" | "false" | "grammar" | "spelling" | undefined;
    placeholder?: string | undefined;
    showSearch?: boolean | undefined;
    searchPlaceholder?: string | undefined;
    debounceMs?: number | undefined;
    pageSize?: number | undefined;
    selectedOptions?: readonly SelectOption<TValue, TData>[] | undefined;
    itemRenderer?: React.ComponentType<SelectItemRendererProps<TData, TValue>> | undefined;
}
export interface SelectSingleValueProps<TData, TValue> {
    type: typeof SELECT_TYPE.SINGLE_SELECT;
    value?: TValue | undefined;
    onValueChange: (value: TValue, option: SelectOption<TValue, TData>) => void;
}
export interface SelectMultiValueProps<TData, TValue> {
    type: typeof SELECT_TYPE.MULTI_SELECT;
    value?: readonly TValue[] | undefined;
    onValueChange: (value: readonly TValue[], option: SelectOption<TValue, TData>) => void;
}
export type SelectValueProps<TData, TValue> = SelectSingleValueProps<TData, TValue> | SelectMultiValueProps<TData, TValue>;
export interface SelectOptionsSource<TData, TValue> {
    renderType?: typeof SELECT_RENDER_TYPE.DEFAULT;
    options: readonly SelectOption<TValue, TData>[];
    data?: never;
    fieldOptionMapper?: never;
    loadOptions?: never;
}
export interface SelectDataSource<TData, TValue> {
    renderType?: typeof SELECT_RENDER_TYPE.DEFAULT;
    options?: never;
    data: readonly TData[];
    fieldOptionMapper: SelectFieldOptionMapper<TData, TValue>;
    loadOptions?: never;
}
export interface SelectAsyncSource<TData, TValue> {
    renderType: typeof SELECT_RENDER_TYPE.ASYNC;
    options?: never;
    data?: never;
    fieldOptionMapper: SelectFieldOptionMapper<TData, TValue>;
    loadOptions: SelectAsyncSearch<TData>;
}
export type SelectSourceProps<TData, TValue> = SelectOptionsSource<TData, TValue> | SelectDataSource<TData, TValue> | SelectAsyncSource<TData, TValue>;
export type SelectProps<TData = unknown, TValue = string> = SelectCommonProps<TData, TValue> & SelectValueProps<TData, TValue> & SelectSourceProps<TData, TValue>;
export interface SelectResolvedOptionsProps<TData, TValue> {
    options: readonly SelectOption<TValue, TData>[];
    searchText: string;
    onSearchChange: (searchText: string) => void;
    loading: boolean;
    hasError: boolean;
    hasNext: boolean;
    onLoadMore: () => void;
}
export type SelectModeProps<TData, TValue> = SelectCommonProps<TData, TValue> & SelectResolvedOptionsProps<TData, TValue> & SelectValueProps<TData, TValue> & {
    onOpenChange?: (open: boolean) => void;
    debounceMs: number;
};
