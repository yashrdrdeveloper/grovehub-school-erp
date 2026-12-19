import { jsx as _jsx } from "react/jsx-runtime";
import _isNil from "lodash/isNil";
import { BUTTON_CONTENT_SLOT_CLASSES } from "../styles/buttonContent.classes";
export const getButtonContentSlot = (content, iconPosition, slot) => {
    if (_isNil(content)) {
        return null;
    }
    return (_jsx("span", { className: BUTTON_CONTENT_SLOT_CLASSES, "data-icon": iconPosition, "data-slot": slot, children: content }));
};
