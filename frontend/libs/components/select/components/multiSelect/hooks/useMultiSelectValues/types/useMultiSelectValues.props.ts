import type { SelectOption } from "../../../../../types/select.props";

export interface UseMultiSelectValuesInput<TData, TValue> {
  options: readonly SelectOption<TValue, TData>[];
  selectedOptions: readonly SelectOption<TValue, TData>[];
  value: readonly TValue[];
  onValueChange: (
    value: readonly TValue[],
    option: SelectOption<TValue, TData>,
  ) => void;
}

export interface MultiSelectValues<TData, TValue> {
  displayOptions: readonly SelectOption<TValue, TData>[];
  onSelect: (option: SelectOption<TValue, TData>) => void;
}

export type UseMultiSelectValues = <TData, TValue>(
  input: UseMultiSelectValuesInput<TData, TValue>,
) => MultiSelectValues<TData, TValue>;
