import type {
  SelectFieldOptionMapper,
  SelectOption,
} from "../../types/select.props";

export type MapSelectDataToOptions = <TData, TValue>(
  data: readonly TData[],
  fieldOptionMapper: SelectFieldOptionMapper<TData, TValue>,
) => SelectOption<TValue, TData>[];

export type MapSelectDataItem = <TData, TValue>(
  fieldOptionMapper: SelectFieldOptionMapper<TData, TValue>,
  dataItem: TData,
) => SelectOption<TValue, TData>;

export type FilterSelectOptions = <TValue, TData>(
  options: readonly SelectOption<TValue, TData>[],
  searchText: string,
) => SelectOption<TValue, TData>[];

export type SelectOptionMatchesSearch = <TValue, TData>(
  normalizedSearchText: string,
  option: SelectOption<TValue, TData>,
) => boolean;

export type GetSelectOptionGroupProps = <TData>(
  mapper: ((data: TData) => string | undefined) | undefined,
  dataItem: TData,
) => { group?: string };

export type GetSelectOptionDisabledProps = <TData>(
  mapper: ((data: TData) => boolean) | undefined,
  dataItem: TData,
) => { disabled?: boolean };
