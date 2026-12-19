export interface UseInputValuesProps<TValue> {
    value?: TValue | undefined;
    defaultValue: TValue;
    isDebounced?: boolean | undefined;
    debounceMs: number;
    onValueChange?: ((value: TValue) => void) | undefined;
    onDebouncedValueChange?: ((value: TValue) => void) | undefined;
}
export interface InputValuesState<TValue> {
    value: TValue;
    setValue: (value: TValue) => void;
    clearValue: () => void;
}
