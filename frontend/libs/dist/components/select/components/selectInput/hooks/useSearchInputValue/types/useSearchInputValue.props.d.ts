import type React from "react";
export interface UseSearchInputValueInput {
    debounceMs: number;
    onSearchChange: (searchText: string) => void;
}
export interface SearchInputValue {
    value: string;
    handleChange: React.ChangeEventHandler<HTMLInputElement>;
    clearSearch: () => void;
}
