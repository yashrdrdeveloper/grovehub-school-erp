import type { SelectOption } from "../../types/select.props";

export interface SelectGroup<TValue = string, TData = unknown> {
  label?: string;
  options: readonly SelectOption<TValue, TData>[];
}

export type SelectGroupOption<TValue = string, TData = unknown> = SelectOption<
  TValue,
  TData
>;

export type GetSelectGroupKey = <TValue, TData>(
  option: SelectGroupOption<TValue, TData>,
) => string;

export type SelectGroupItemRenderer = <TValue, TData>(
  groupedOptions: Record<string, readonly SelectGroupOption<TValue, TData>[]>,
  key: string,
) => SelectGroup<TValue, TData>;

export type GetSelectGroups = <TValue, TData>(
  options: readonly SelectOption<TValue, TData>[],
) => SelectGroup<TValue, TData>[];
