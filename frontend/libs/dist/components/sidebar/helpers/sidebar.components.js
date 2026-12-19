import { jsx as _jsx } from "react/jsx-runtime";
import { SidebarItem } from "../components/sidebarItem";
import { SidebarToggle } from "../components/sidebarToggle";
export const getSidebarItems = (props = {}) => {
    const { collapsed = false, itemClassName = "", items = [] } = props;
    return items.map((item) => (_jsx(SidebarItem, { className: itemClassName, collapsed: collapsed, item: item }, item.id)));
};
export const getSidebarToggle = (props = {}) => {
    const { className = "", collapsed = false, collapseLabel, deviceConfig, expandLabel, label, onToggle, } = props;
    if (!deviceConfig?.showToggle || label === undefined)
        return null;
    return (_jsx(SidebarToggle, { className: className, collapsed: collapsed, collapseLabel: collapseLabel, expandLabel: expandLabel, label: label, onToggle: onToggle }));
};
