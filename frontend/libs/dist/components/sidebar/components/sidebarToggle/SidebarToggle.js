import { jsx as _jsx } from "react/jsx-runtime";
import { Button, BUTTON_VARIANT } from "../../../button";
import { CONTROL_SIZE } from "../../../constants/controlSize";
import { getSidebarToggleProps } from "./helpers/sidebarToggle.components";
export const SidebarToggle = (props) => {
    const { className, onToggle } = props;
    if (onToggle === undefined)
        return null;
    const toggleProps = getSidebarToggleProps(props);
    return (_jsx(Button, { "aria-label": toggleProps.label, className: className, iconOnly: true, onClick: onToggle, size: CONTROL_SIZE.MD, type: "button", variant: BUTTON_VARIANT.GHOST, children: toggleProps.icon }));
};
