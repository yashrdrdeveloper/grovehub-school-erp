import type {
  SelectFieldOptionMapper,
  SelectOption,
} from "../../../../types/select.props";

export interface DefaultSelectOptionsSource<TData, TValue> {
  options: readonly SelectOption<TValue, TData>[] | undefined;
  data: readonly TData[] | undefined;
  fieldOptionMapper: SelectFieldOptionMapper<TData, TValue> | undefined;
}

export type GetDefaultSelectOptions = <TData, TValue>(
  source: DefaultSelectOptionsSource<TData, TValue>,
) => readonly SelectOption<TValue, TData>[];
