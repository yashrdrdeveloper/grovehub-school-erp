import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../utils/cn";
import { Input, INPUT_TYPE } from "../../../input";
import { SELECT_DEFAULT_DEBOUNCE_MS } from "../../constants/select.defaults";
import { SELECT_ACCESSIBILITY_ROLE } from "../../constants/select.accessibility";
import { SELECT_SEARCH_PLACEHOLDER } from "../../constants/select.text";
import { getSelectInputClearAction } from "./helpers/selectInput.components";
import { useSearchInputValue } from "./hooks/useSearchInputValue";
export const SelectInput = (props) => {
    const { className, debounceMs = SELECT_DEFAULT_DEBOUNCE_MS, onSearchChange, placeholder = SELECT_SEARCH_PLACEHOLDER, } = props;
    const { clearSearch, handleChange, value } = useSearchInputValue({
        debounceMs,
        onSearchChange,
    });
    const clearAction = getSelectInputClearAction({ clearSearch, value });
    const accessibleName = __(placeholder);
    return (_jsx(Input, { "aria-label": accessibleName, autoComplete: "off", className: cn("[&::-webkit-search-cancel-button]:appearance-none [&::-webkit-search-decoration]:appearance-none", className), clearable: false, onChange: handleChange, placeholder: accessibleName, role: SELECT_ACCESSIBILITY_ROLE.SEARCHBOX, suffix: clearAction, type: INPUT_TYPE.SEARCH, value: value }));
};
