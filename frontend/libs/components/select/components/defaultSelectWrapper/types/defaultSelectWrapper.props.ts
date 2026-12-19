import type {
  SelectCommonProps,
  SelectDataSource,
  SelectOptionsSource,
  SelectMultiValueProps,
  SelectSingleValueProps,
} from "../../../types/select.props";

type DefaultSelectSourceProps<TData, TValue> =
  SelectOptionsSource<TData, TValue> | SelectDataSource<TData, TValue>;

export type DefaultSelectWrapperProps<TData, TValue> = SelectCommonProps<
  TData,
  TValue
> &
  (
    | (SelectSingleValueProps<TData, TValue> &
        DefaultSelectSourceProps<TData, TValue>)
    | (SelectMultiValueProps<TData, TValue> &
        DefaultSelectSourceProps<TData, TValue>)
  );
