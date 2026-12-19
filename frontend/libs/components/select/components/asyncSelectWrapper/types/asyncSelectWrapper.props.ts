import type {
  SelectAsyncSource,
  SelectCommonProps,
  SelectValueProps,
} from "../../../types/select.props";

export type AsyncSelectWrapperProps<TData, TValue> = SelectCommonProps<
  TData,
  TValue
> &
  SelectValueProps<TData, TValue> &
  SelectAsyncSource<TData, TValue>;
