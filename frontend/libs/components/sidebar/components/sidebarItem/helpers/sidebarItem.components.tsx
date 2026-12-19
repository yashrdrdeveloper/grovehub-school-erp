import { cn } from "../../../../../utils/cn";
import { TEXT_AS, Text } from "../../../../text";
import { SIDEBAR_CURRENT_PAGE } from "../../constants/sidebar.currentPage";
import { SIDEBAR_ITEM_CLASSES, SIDEBAR_SCREEN_READER_CLASSES } from "../styles/sidebarItem.classes";
import type { SidebarItemProps } from "../types/sidebarItem.props";
import type { SidebarItemRenderProps } from "./types/sidebarItem.components";

export const getSidebarItemProps = (props: SidebarItemProps): SidebarItemRenderProps => {
  const { className, collapsed, item } = props;
  const { current, href, label } = item;
  const itemLabel = collapsed ? (
    <span className={SIDEBAR_SCREEN_READER_CLASSES}>{label}</span>
  ) : (
    <Text as={TEXT_AS.SPAN}>{label}</Text>
  );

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
