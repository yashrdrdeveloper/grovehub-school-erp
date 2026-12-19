import { jsx as _jsx } from "react/jsx-runtime";
import { Eye, EyeOff } from "lucide-react";
import { Button, BUTTON_VARIANT } from "../../../../../button";
import { CONTROL_SIZE } from "../../../../../constants/controlSize";
import { getInputSecretToggleLabel } from "./helpers/inputSecretToggle.label";
import { INPUT_SECRET_ICON_CLASSES } from "../../../../styles/input.classes";
export const SecretToggle = (props) => {
    const { onToggle, visible } = props;
    const label = getInputSecretToggleLabel(visible);
    const icon = getSecretToggleIcon(visible);
    return (_jsx(Button, { "aria-label": __(label), "aria-pressed": visible, iconOnly: true, onClick: onToggle, size: CONTROL_SIZE.SM, type: "button", variant: BUTTON_VARIANT.GHOST, children: icon }));
};
const getSecretToggleIcon = (visible) => {
    if (visible)
        return _jsx(EyeOff, { "aria-hidden": "true", className: INPUT_SECRET_ICON_CLASSES });
    return _jsx(Eye, { "aria-hidden": "true", className: INPUT_SECRET_ICON_CLASSES });
};
