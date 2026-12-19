import { createElement as _createElement } from "react";
import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../helpers/cn";
import { Icon } from "../../../icon/Icon";
import { Link } from "../../../link/Link";
import { TEXT_AS, Text } from "../../../text";
import { SIDEBAR_CURRENT_PAGE } from "../../constants/sidebar.currentPage";
import { SIDEBAR_CURRENT_ITEM_CLASSES, SIDEBAR_ICON_CLASSES, SIDEBAR_ITEM_CLASSES, SIDEBAR_SCREEN_READER_CLASSES } from "../../styles/sidebarItem.classes";
export const SidebarItem = (props) => {
    const { collapsed, current, href, icon, id, label } = props;
    const classes = cn(SIDEBAR_ITEM_CLASSES, current && SIDEBAR_CURRENT_ITEM_CLASSES);
    let itemLabel = _jsx(Text, { as: TEXT_AS.SPAN, children: label });
    if (collapsed)
        itemLabel = _jsx("span", { className: SIDEBAR_SCREEN_READER_CLASSES, children: label });
    const linkProps = { children: itemLabel, className: classes, href };
    if (current)
        linkProps["aria-current"] = SIDEBAR_CURRENT_PAGE;
    return _createElement(Link, { ...linkProps, key: id },
        _jsx(Icon, { className: SIDEBAR_ICON_CLASSES, icon: icon, size: "md" }),
        itemLabel);
};
