import type {
  SelectCommonProps,
  SelectMultiValueProps,
  SelectResolvedOptionsProps,
} from "../../../types/select.props";

export type MultiSelectProps<TData, TValue> = SelectCommonProps<TData, TValue> &
  SelectMultiValueProps<TData, TValue> &
  SelectResolvedOptionsProps<TData, TValue> & {
    onOpenChange?: (open: boolean) => void;
    debounceMs: number;
  };
