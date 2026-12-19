import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { cn } from "../../../../utils/cn";
import { CONTAINER_TYPE, Container } from "../../../container";
import { getSidebarItems, getSidebarToggle } from "../../helpers/sidebar.components";
import { getSidebarCollapsed } from "./helpers/sidebarTemplate.collapsed";
import { getSidebarDeviceConfig } from "./helpers/deviceConfig/sidebar.deviceConfig";
import { SIDEBAR_CLASSES, SIDEBAR_CONTENT_CLASSES } from "../../styles/sidebar.classes";
export const SidebarTemplate = (props) => {
    const { className, collapsed, collapseLabel, expandLabel, items, label, onToggle } = props;
    const breakpoint = useBreakpoint();
    const deviceConfig = getSidebarDeviceConfig(breakpoint);
    const isCollapsed = getSidebarCollapsed(collapsed, deviceConfig.defaultCollapsed);
    const renderedItems = getSidebarItems({
        collapsed: isCollapsed,
        itemClassName: deviceConfig.itemClassName,
        items,
    });
    const toggle = getSidebarToggle({
        className: deviceConfig.toggleClassName,
        collapsed: isCollapsed,
        collapseLabel,
        deviceConfig,
        expandLabel,
        label,
        onToggle,
    });
    return (_jsxs("nav", { "aria-label": label, className: cn(SIDEBAR_CLASSES, deviceConfig.sidebarClassName, className), children: [_jsx(Container, { className: cn(SIDEBAR_CONTENT_CLASSES, deviceConfig.contentClassName), gap: "xs", type: deviceConfig.contentType === "flex" ? CONTAINER_TYPE.FLEX : CONTAINER_TYPE.STACK, children: renderedItems }), toggle] }));
};
