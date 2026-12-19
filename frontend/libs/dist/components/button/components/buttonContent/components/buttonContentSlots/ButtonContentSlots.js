import { jsx as _jsx, Fragment as _Fragment, jsxs as _jsxs } from "react/jsx-runtime";
import { getButtonContentSlot } from "../../helpers/buttonContent.slots";
import { BUTTON_ICON_POSITION } from "../../../../constants/button.iconPosition";
import { BUTTON_CONTENT_SLOT } from "../../../../constants/button.contentSlot";
export const ButtonContentSlots = (props) => {
    const { children, labelClassName, prefix, suffix } = props;
    return (_jsxs(_Fragment, { children: [getButtonContentSlot(prefix, BUTTON_ICON_POSITION.INLINE_START, BUTTON_CONTENT_SLOT.PREFIX), _jsx("span", { className: labelClassName, "data-slot": BUTTON_CONTENT_SLOT.LABEL, children: children }), getButtonContentSlot(suffix, BUTTON_ICON_POSITION.INLINE_END, BUTTON_CONTENT_SLOT.SUFFIX)] }));
};
