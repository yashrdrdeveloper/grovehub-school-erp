import {
  SELECT_DEFAULT_PLACEHOLDER,
  SELECT_SEARCH_PLACEHOLDER,
} from "../../../constants/select.text";
import type { SelectModeRendererProps } from "../types/selectModeRenderer.props";
import type { SelectTemplateProps } from "../../../templates/selectTemplate/types/selectTemplate.props";
import type {
  GetSelectModeTemplateProps,
  SelectModeTemplatePropsOptions,
} from "./types/selectModeRenderer.templateProps";

export const getSelectModeTemplateProps: GetSelectModeTemplateProps = <
  TData,
  TValue,
>(
  props: SelectModeRendererProps<TData, TValue>,
  options: SelectModeTemplatePropsOptions<TData, TValue>,
) => {
  const { displayValue, onOpenChange, onSelect, open, selectedValues } =
    options;
  const {
    "aria-describedby": ariaDescribedBy,
    "aria-invalid": ariaInvalid,
    className,
    debounceMs,
    disabled = false,
    hasError,
    hasNext,
    id,
    invalid = false,
    itemRenderer,
    label,
    loading,
    onLoadMore,
    onSearchChange,
    options: resolvedOptions,
    placeholder = SELECT_DEFAULT_PLACEHOLDER,
    required = false,
    searchPlaceholder = SELECT_SEARCH_PLACEHOLDER,
    searchText,
    showSearch = true,
    type,
  } = props;
  
  const triggerProps = {
    "aria-describedby": ariaDescribedBy,
    "aria-invalid": ariaInvalid,
    className,
    disabled,
    expanded: open,
    id,
    invalid,
    label,
    placeholder,
    required,
    value: displayValue,
  };

  const panelProps = {
    debounceMs,
    hasError,
    hasNext,
    itemRenderer,
    label,
    loading,
    onLoadMore,
    onSearchChange,
    onSelect,
    options: resolvedOptions,
    searchPlaceholder,
    searchText,
    selectedValues,
    showSearch,
    type,
  };

  const templateProps: SelectTemplateProps<TData, TValue> = {
    disabled,
    label,
    onOpenChange,
    open,
    panelProps,
    triggerProps,
  };

  return templateProps;
};
