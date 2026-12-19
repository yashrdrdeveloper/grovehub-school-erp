import { jsx as _jsx } from "react/jsx-runtime";
import { X } from "lucide-react";
import { Button, BUTTON_VARIANT } from "../../../button";
import { CONTROL_SIZE } from "../../../constants/controlSize";
import { INPUT_CLEAR_ICON_CLASSES } from "../../styles/input.classes";
export const InputClearAction = (props) => {
    const { clearable, disabled, label, onClear } = props;
    if (!clearable || onClear === undefined) {
        return null;
    }
    return (_jsx(Button, { "aria-label": label, disabled: disabled, iconOnly: true, onClick: onClear, size: CONTROL_SIZE.SM, type: "button", variant: BUTTON_VARIANT.GHOST, children: _jsx(X, { "aria-hidden": "true", className: INPUT_CLEAR_ICON_CLASSES }) }));
};
