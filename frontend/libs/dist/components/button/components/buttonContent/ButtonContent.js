import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { ButtonLoadingIndicator } from "../buttonLoadingIndicator";
import { ButtonContentSlots } from "./components/buttonContentSlots";
import { BUTTON_CONTENT_SLOT } from "../../constants/button.contentSlot";
import { BUTTON_CONTENT_LOADING_CLASSES, BUTTON_CONTENT_LOADING_HIDDEN_CLASSES, BUTTON_CONTENT_LOADING_LABEL_CLASSES, } from "./styles/buttonContent.classes";
export const ButtonContent = (props) => {
    const { children, labelClassName, loading, prefix, suffix } = props;
    if (loading) {
        return (_jsxs("span", { className: BUTTON_CONTENT_LOADING_CLASSES, children: [_jsx("span", { "aria-hidden": "true", className: BUTTON_CONTENT_LOADING_HIDDEN_CLASSES, children: _jsx(ButtonContentSlots, { labelClassName: labelClassName, prefix: prefix, suffix: suffix, children: children }) }), _jsx(ButtonLoadingIndicator, { className: "absolute" }), _jsx("span", { className: BUTTON_CONTENT_LOADING_LABEL_CLASSES, "data-slot": BUTTON_CONTENT_SLOT.LABEL, children: children })] }));
    }
    return (_jsx(ButtonContentSlots, { labelClassName: labelClassName, prefix: prefix, suffix: suffix, children: children }));
};
