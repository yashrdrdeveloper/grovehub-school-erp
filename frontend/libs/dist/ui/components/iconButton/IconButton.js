import { jsx as _jsx } from "react/jsx-runtime";
import { Button } from "../button/Button";
import { CONTROL_SIZE } from "../types/controlSize";
import { ICON_BUTTON_CLASSES } from "./styles/iconButton.classes";
export const IconButton = (props) => {
    const { children, label, size = CONTROL_SIZE.MD, type = "button", ...rest } = props;
    return _jsx(Button, { "aria-label": label, className: ICON_BUTTON_CLASSES, size: size, type: type, ...rest, children: children });
};
