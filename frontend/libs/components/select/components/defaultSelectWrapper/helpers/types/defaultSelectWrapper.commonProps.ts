import type {
  SelectCommonProps,
  SelectResolvedOptionsProps,
} from "../../../../types/select.props";
import type { DefaultSelectWrapperProps } from "../../types/defaultSelectWrapper.props";

export interface DefaultSelectWrapperCommonPropsOptions<TData, TValue> {
  options: SelectResolvedOptionsProps<TData, TValue>["options"];
  searchText: string;
  onSearchChange: (searchText: string) => void;
}

export type DefaultSelectWrapperCommonProps<TData, TValue> = SelectCommonProps<
  TData,
  TValue
> &
  SelectResolvedOptionsProps<TData, TValue> & { debounceMs: number };

export type GetDefaultSelectWrapperCommonProps = <TData, TValue>(
  props: DefaultSelectWrapperProps<TData, TValue>,
  options: DefaultSelectWrapperCommonPropsOptions<TData, TValue>,
) => DefaultSelectWrapperCommonProps<TData, TValue>;
