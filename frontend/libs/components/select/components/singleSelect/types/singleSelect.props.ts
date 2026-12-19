import type {
  SelectCommonProps,
  SelectResolvedOptionsProps,
  SelectSingleValueProps,
} from "../../../types/select.props";

export type SingleSelectProps<TData, TValue> = SelectCommonProps<
  TData,
  TValue
> &
  SelectSingleValueProps<TData, TValue> &
  SelectResolvedOptionsProps<TData, TValue> & {
    onOpenChange?: (open: boolean) => void;
    debounceMs: number;
  };
