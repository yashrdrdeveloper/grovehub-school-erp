import type React from "react";
import type { SelectOption } from "../../../types/select.props";
import type { SelectItemRendererProps } from "../../../types/select.props";
import type { SelectType } from "../../../constants/types/select.type";
export interface SelectPanelProps<TData, TValue> {
    className?: string;
    label: string;
    type: SelectType;
    options: readonly SelectOption<TValue, TData>[];
    selectedValues: readonly TValue[];
    searchPlaceholder: string;
    debounceMs: number;
    showSearch: boolean;
    loading: boolean;
    hasError: boolean;
    hasNext: boolean;
    onSearchChange: (searchText: string) => void;
    onLoadMore: () => void;
    onSelect: (option: SelectOption<TValue, TData>) => void;
    itemRenderer: React.ComponentType<SelectItemRendererProps<TData, TValue>> | undefined;
}
