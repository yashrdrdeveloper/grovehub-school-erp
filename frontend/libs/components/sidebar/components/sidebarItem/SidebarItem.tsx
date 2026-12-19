import type React from "react";
import { ICON_SIZE, Icon } from "../../../icon";
import { Link } from "../../../link";
import { getSidebarItemProps } from "./helpers/sidebarItem.components";
import type { SidebarItemProps } from "./types/sidebarItem.props";

export const SidebarItem: React.FC<SidebarItemProps> = (props) => {
  const { className, collapsed, item } = props;
  const { icon } = item;
  const itemProps = getSidebarItemProps({ className, collapsed, item });

  return (
    <Link {...itemProps.linkProps}>
      <Icon className="size-4" icon={icon} size={ICON_SIZE.MEDIUM} />
      {itemProps.label}
    </Link>
  );
};
