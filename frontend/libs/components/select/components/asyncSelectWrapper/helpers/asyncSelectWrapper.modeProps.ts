import type { SelectModeRendererProps } from "../../selectModeRenderer/types/selectModeRenderer.props";
import type { AsyncSelectWrapperProps } from "../types/asyncSelectWrapper.props";
import { SELECT_DEFAULT_DEBOUNCE_MS } from "../../../constants/select.defaults";
import {
  SELECT_DEFAULT_PLACEHOLDER,
  SELECT_SEARCH_PLACEHOLDER,
} from "../../../constants/select.text";
import type {
  AsyncSelectWrapperModePropsOptions,
  GetAsyncSelectWrapperModeProps,
} from "./types/asyncSelectWrapper.modeProps";

export const getAsyncSelectWrapperModeProps: GetAsyncSelectWrapperModeProps = <
  TData,
  TValue,
>(
  props: AsyncSelectWrapperProps<TData, TValue>,
  options: AsyncSelectWrapperModePropsOptions<TData, TValue>,
): SelectModeRendererProps<TData, TValue> => {
  const {
    asyncOptions,
    onOpenChange,
    onSearchChange,
    options: resolvedOptions,
    searchText,
  } = options;

  const {
    "aria-describedby": ariaDescribedBy,
    "aria-invalid": ariaInvalid,
    className,
    disabled,
    debounceMs = SELECT_DEFAULT_DEBOUNCE_MS,
    id,
    invalid,
    itemRenderer,
    label,
    name,
    placeholder = SELECT_DEFAULT_PLACEHOLDER,
    required,
    searchPlaceholder = SELECT_SEARCH_PLACEHOLDER,
    selectedOptions,
    showSearch = true,
  } = props;

  const { hasError, hasNext, loadMore, loading } = asyncOptions;

  const commonModeProps = {
    label,
    id,
    name,
    className,
    disabled,
    required,
    invalid,
    selectedOptions,
    itemRenderer,
    "aria-describedby": ariaDescribedBy,
    "aria-invalid": ariaInvalid,
    placeholder,
    debounceMs,
    searchPlaceholder,
    showSearch,
    options: resolvedOptions,
    searchText,
    onSearchChange,
    loading,
    hasError,
    hasNext,
    onLoadMore: loadMore,
    onOpenChange,
  };

  return { ...props, ...commonModeProps };
};
