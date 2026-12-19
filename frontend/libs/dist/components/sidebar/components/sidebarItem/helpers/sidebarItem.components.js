import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../../utils/cn";
import { TEXT_AS, Text } from "../../../../text";
import { SIDEBAR_CURRENT_PAGE } from "../../constants/sidebar.currentPage";
import { SIDEBAR_ITEM_CLASSES, SIDEBAR_SCREEN_READER_CLASSES } from "../styles/sidebarItem.classes";
export const getSidebarItemProps = (props) => {
    const { className, collapsed, item } = props;
    const { current, href, label } = item;
    const itemLabel = collapsed ? (_jsx("span", { className: SIDEBAR_SCREEN_READER_CLASSES, children: label })) : (_jsx(Text, { as: TEXT_AS.SPAN, children: label }));
    return {
        label: itemLabel,
        linkProps: {
            "aria-current": current ? SIDEBAR_CURRENT_PAGE : undefined,
            className: cn(SIDEBAR_ITEM_CLASSES, current && "bg-accent font-medium text-accent-foreground", className),
            href,
            title: collapsed ? label : undefined,
        },
    };
};
