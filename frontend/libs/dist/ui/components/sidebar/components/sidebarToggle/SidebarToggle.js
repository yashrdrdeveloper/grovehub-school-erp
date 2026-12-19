import { jsx as _jsx } from "react/jsx-runtime";
import { BUTTON_VARIANT } from "../../../button";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { IconButton } from "../../../iconButton/IconButton";
import { CONTROL_SIZE } from "../../../types/controlSize";
import { SIDEBAR_TOGGLE_ICON_CLASSES } from "../../styles/sidebarItem.classes";
export const SidebarToggle = (props) => {
    const { collapsed = false, collapseLabel, expandLabel, label, onToggle } = props;
    if (!onToggle)
        return null;
    let icon = _jsx(PanelLeftClose, { "aria-hidden": "true", className: SIDEBAR_TOGGLE_ICON_CLASSES });
    let buttonLabel = collapseLabel ?? label;
    if (collapsed) {
        icon = _jsx(PanelLeftOpen, { "aria-hidden": "true", className: SIDEBAR_TOGGLE_ICON_CLASSES });
        buttonLabel = expandLabel ?? label;
    }
    return _jsx(IconButton, { label: buttonLabel, onClick: onToggle, size: CONTROL_SIZE.MD, variant: BUTTON_VARIANT.GHOST, children: icon });
};
