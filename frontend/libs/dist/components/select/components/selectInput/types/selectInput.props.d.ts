export interface SelectInputProps {
    className?: string;
    placeholder?: string;
    debounceMs?: number;
    onSearchChange: (searchText: string) => void;
}
