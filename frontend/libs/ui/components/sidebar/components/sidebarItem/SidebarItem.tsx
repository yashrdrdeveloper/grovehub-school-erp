import type React from "react";
import { cn } from "../../../../helpers/cn";
import { Icon } from "../../../icon/Icon";
import { Link } from "../../../link/Link";
import { TEXT_AS, Text } from "../../../text";
import { SIDEBAR_CURRENT_PAGE } from "../../constants/sidebar.currentPage";
import { SIDEBAR_CURRENT_ITEM_CLASSES, SIDEBAR_ICON_CLASSES, SIDEBAR_ITEM_CLASSES, SIDEBAR_SCREEN_READER_CLASSES } from "../../styles/sidebarItem.classes";
import type { SidebarItem as SidebarItemProps } from "../../types/sidebar.props";

export const SidebarItem: React.FC<SidebarItemProps & { collapsed: boolean }> = (props) => {
  const { collapsed, current, href, icon, id, label } = props;
  const classes = cn(SIDEBAR_ITEM_CLASSES, current && SIDEBAR_CURRENT_ITEM_CLASSES);
  let itemLabel: React.ReactNode = <Text as={TEXT_AS.SPAN}>{label}</Text>;
  if (collapsed) itemLabel = <span className={SIDEBAR_SCREEN_READER_CLASSES}>{label}</span>;
  const linkProps: React.ComponentProps<typeof Link> = { children: itemLabel, className: classes, href };
  if (current) linkProps["aria-current"] = SIDEBAR_CURRENT_PAGE;
  return <Link {...linkProps} key={id}><Icon className={SIDEBAR_ICON_CLASSES} icon={icon} size="md" />{itemLabel}</Link>;
};
