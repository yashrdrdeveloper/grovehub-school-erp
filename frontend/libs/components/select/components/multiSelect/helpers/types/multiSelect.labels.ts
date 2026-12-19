import type { SelectOption } from "../../../../types/select.props";

export type GetMultiSelectLabels = <TData, TValue>(
  options: readonly SelectOption<TValue, TData>[],
  selectedValues: readonly TValue[],
) => string;

export type FindSelectOptionLabel = <TData, TValue>(
  options: readonly SelectOption<TValue, TData>[],
  value: TValue,
) => string | undefined;

export type SelectOptionMatchesValue = <TData, TValue>(
  value: TValue,
  option: SelectOption<TValue, TData>,
) => boolean;
