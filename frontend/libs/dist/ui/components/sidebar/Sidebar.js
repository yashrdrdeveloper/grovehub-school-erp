import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import map from "lodash/map";
import { Stack } from "../stack/Stack";
import { cn } from "../../helpers/cn";
import { SIDEBAR_CLASSES, SIDEBAR_CONTENT_CLASSES } from "./styles/sidebar.classes";
import { SidebarItem } from "./components/sidebarItem/SidebarItem";
import { SidebarToggle } from "./components/sidebarToggle/SidebarToggle";
export const Sidebar = (props) => {
    const { collapsed = false, items, label, onToggle } = props;
    const renderItem = (item) => {
        if (item.current === undefined)
            return _jsx(SidebarItem, { collapsed: collapsed, href: item.href, icon: item.icon, id: item.id, label: item.label }, item.id);
        return _jsx(SidebarItem, { collapsed: collapsed, current: item.current, href: item.href, icon: item.icon, id: item.id, label: item.label }, item.id);
    };
    const toggleProps = { ...props, items, label };
    if (onToggle !== undefined)
        toggleProps.onToggle = onToggle;
    return _jsxs("nav", { "aria-label": label, className: cn(SIDEBAR_CLASSES), children: [_jsx(Stack, { className: SIDEBAR_CONTENT_CLASSES, gap: "xs", children: map(items, renderItem) }), _jsx(SidebarToggle, { ...toggleProps })] });
};
