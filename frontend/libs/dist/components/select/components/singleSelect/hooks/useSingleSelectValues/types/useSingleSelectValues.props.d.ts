import type { SelectOption } from "../../../../../types/select.props";
export interface UseSingleSelectValuesInput<TData, TValue> {
    options: readonly SelectOption<TValue, TData>[];
    selectedOptions: readonly SelectOption<TValue, TData>[];
    onValueChange: (value: TValue, option: SelectOption<TValue, TData>) => void;
}
export interface SingleSelectValues<TData, TValue> {
    displayOptions: readonly SelectOption<TValue, TData>[];
    onSelect: (option: SelectOption<TValue, TData>) => void;
}
export type UseSingleSelectValues = <TData, TValue>(input: UseSingleSelectValuesInput<TData, TValue>) => SingleSelectValues<TData, TValue>;
