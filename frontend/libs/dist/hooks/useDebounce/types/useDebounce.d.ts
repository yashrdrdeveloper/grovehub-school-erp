export interface DebouncedValue<Value> {
    value: Value;
    cancel: () => void;
}
export type UseDebounce = <Value>(value: Value, delayMs: number) => DebouncedValue<Value>;
