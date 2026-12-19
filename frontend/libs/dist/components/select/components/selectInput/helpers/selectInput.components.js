import { jsx as _jsx } from "react/jsx-runtime";
import _gt from "lodash/gt";
import _size from "lodash/size";
import { X } from "lucide-react";
import { Button, BUTTON_VARIANT } from "../../../../button";
import { CONTROL_SIZE } from "../../../../constants/controlSize";
import { SELECT_SEARCH_CLEAR_LABEL } from "../../../constants/select.text";
import { SELECT_INPUT_CLEAR_BUTTON_CLASSES } from "../styles/selectInput.classes";
export const getSelectInputClearAction = (input) => {
    const { clearSearch, value } = input;
    const hasSearchValue = _gt(_size(value), 0);
    if (!hasSearchValue) {
        return null;
    }
    return (_jsx(Button, { "aria-label": __(SELECT_SEARCH_CLEAR_LABEL), className: SELECT_INPUT_CLEAR_BUTTON_CLASSES, onClick: clearSearch, size: CONTROL_SIZE.SM, type: "button", variant: BUTTON_VARIANT.GHOST, children: _jsx(X, { "aria-hidden": "true" }) }));
};
