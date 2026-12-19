import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { ICON_SIZE, Icon } from "../../../icon";
import { Link } from "../../../link";
import { getSidebarItemProps } from "./helpers/sidebarItem.components";
export const SidebarItem = (props) => {
    const { className, collapsed, item } = props;
    const { icon } = item;
    const itemProps = getSidebarItemProps({ className, collapsed, item });
    return (_jsxs(Link, { ...itemProps.linkProps, children: [_jsx(Icon, { className: "size-4", icon: icon, size: ICON_SIZE.MEDIUM }), itemProps.label] }));
};
