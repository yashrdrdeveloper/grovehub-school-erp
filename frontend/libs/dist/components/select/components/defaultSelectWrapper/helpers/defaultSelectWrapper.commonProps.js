import _noop from "lodash/noop";
import { SELECT_DEFAULT_DEBOUNCE_MS } from "../../../constants/select.defaults";
import { SELECT_DEFAULT_PLACEHOLDER, SELECT_SEARCH_PLACEHOLDER, } from "../../../constants/select.text";
export const getDefaultSelectWrapperCommonProps = (props, options) => {
    const { onSearchChange, options: resolvedOptions, searchText } = options;
    const { "aria-describedby": ariaDescribedBy, "aria-invalid": ariaInvalid, className, debounceMs = SELECT_DEFAULT_DEBOUNCE_MS, disabled, id, invalid, itemRenderer, label, name, placeholder = SELECT_DEFAULT_PLACEHOLDER, required, searchPlaceholder = SELECT_SEARCH_PLACEHOLDER, selectedOptions, showSearch = true, } = props;
    const commonProps = {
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
        loading: false,
        hasError: false,
        hasNext: false,
        onLoadMore: _noop,
    };
    return commonProps;
};
