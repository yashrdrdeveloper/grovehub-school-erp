export interface UseControllableStateOptions<Value> {
    value?: Value;
    defaultValue: Value;
    onChange?: (value: Value) => void;
}
export type UseControllableState = <Value>(options: UseControllableStateOptions<Value>) => readonly [Value, (next: Value | ((current: Value) => Value)) => void];
