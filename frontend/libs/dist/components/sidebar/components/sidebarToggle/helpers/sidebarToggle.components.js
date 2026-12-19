import { jsx as _jsx } from "react/jsx-runtime";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
export const getSidebarToggleProps = (props) => {
    const { collapsed, collapseLabel, expandLabel, label } = props;
    const icon = collapsed ? (_jsx(PanelLeftOpen, { "aria-hidden": "true", className: "size-4" })) : (_jsx(PanelLeftClose, { "aria-hidden": "true", className: "size-4" }));
    const toggleLabel = collapsed ? (expandLabel ?? label) : (collapseLabel ?? label);
    return { icon, label: toggleLabel };
};
