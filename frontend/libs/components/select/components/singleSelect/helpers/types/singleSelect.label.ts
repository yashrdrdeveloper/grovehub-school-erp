import type { SelectOption } from "../../../../types/select.props";

export type GetSingleSelectLabel = <TData, TValue>(
  options: readonly SelectOption<TValue, TData>[],
  value: TValue | undefined,
) => string;

export type SelectOptionMatchesValue = <TData, TValue>(
  value: TValue | undefined,
  option: SelectOption<TValue, TData>,
) => boolean;
