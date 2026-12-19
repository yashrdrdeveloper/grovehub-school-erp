import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { Eye, EyeOff } from "lucide-react";
import { useState } from "react";
import { __ } from "../../../i18n/translate";
import { BUTTON_VARIANT } from "../button";
import { IconButton } from "../iconButton/IconButton";
import { Input } from "../input/Input";
import { CONTROL_SIZE } from "../types/controlSize";
import { PASSWORD_INPUT_CLASSES, PASSWORD_INPUT_WRAPPER_CLASSES, PASSWORD_VISIBILITY_BUTTON_CLASSES, PASSWORD_VISIBILITY_ICON_CLASSES } from "./styles/passwordInput.classes";
export const PasswordInput = (props) => {
    const { size = CONTROL_SIZE.MD, ...rest } = props;
    const [isVisible, setIsVisible] = useState(false);
    let label = __("Show password");
    let inputType = "password";
    let visibilityIcon = _jsx(Eye, { "aria-hidden": "true", className: PASSWORD_VISIBILITY_ICON_CLASSES });
    if (isVisible) {
        label = __("Hide password");
        inputType = "text";
        visibilityIcon = _jsx(EyeOff, { "aria-hidden": "true", className: PASSWORD_VISIBILITY_ICON_CLASSES });
    }
    return _jsxs("div", { className: PASSWORD_INPUT_WRAPPER_CLASSES, children: [_jsx(Input, { autoComplete: "current-password", className: PASSWORD_INPUT_CLASSES, size: size, type: inputType, ...rest }), _jsx(IconButton, { "aria-pressed": isVisible, className: PASSWORD_VISIBILITY_BUTTON_CLASSES, label: label, onClick: () => setIsVisible((visible) => !visible), size: CONTROL_SIZE.SM, variant: BUTTON_VARIANT.GHOST, children: visibilityIcon })] });
};
