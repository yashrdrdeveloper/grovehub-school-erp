import map from "lodash/map";
import type React from "react";
import { CONTAINER_TYPE, Container } from "../container";
import { cn } from "../../helpers/cn";
import { SIDEBAR_CLASSES, SIDEBAR_CONTENT_CLASSES } from "./styles/sidebar.classes";
import { SidebarItem } from "./components/sidebarItem/SidebarItem";
import { SidebarToggle } from "./components/sidebarToggle/SidebarToggle";
import type { SidebarProps } from "./types/sidebar.props";

export const Sidebar: React.FC<SidebarProps> = (props) => {
  const { collapsed = false, items, label, onToggle } = props;
  const renderItem = (item: SidebarProps["items"][number]): React.JSX.Element => {
    if (item.current === undefined) return <SidebarItem collapsed={collapsed} href={item.href} icon={item.icon} id={item.id} key={item.id} label={item.label} />;
    return <SidebarItem collapsed={collapsed} current={item.current} href={item.href} icon={item.icon} id={item.id} key={item.id} label={item.label} />;
  };
  const toggleProps: SidebarProps = { ...props, items, label };
  if (onToggle !== undefined) toggleProps.onToggle = onToggle;
  return <nav aria-label={label} className={cn(SIDEBAR_CLASSES)}><Container className={SIDEBAR_CONTENT_CLASSES} gap="xs" type={CONTAINER_TYPE.STACK}>{map(items, renderItem)}</Container><SidebarToggle {...toggleProps} /></nav>;
};
