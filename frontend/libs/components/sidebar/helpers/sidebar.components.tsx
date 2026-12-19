import type React from "react";
import { SidebarItem } from "../components/sidebarItem";
import { SidebarToggle } from "../components/sidebarToggle";
import type { SidebarItemsInput, SidebarToggleInput } from "./types/sidebar.components";

export const getSidebarItems = (props: SidebarItemsInput = {}): React.ReactNode => {
  const { collapsed = false, itemClassName = "", items = [] } = props;

  return items.map((item) => (
    <SidebarItem className={itemClassName} collapsed={collapsed} item={item} key={item.id} />
  ));
};

export const getSidebarToggle = (props: SidebarToggleInput = {}): React.ReactNode => {
  const {
    className = "",
    collapsed = false,
    collapseLabel,
    deviceConfig,
    expandLabel,
    label,
    onToggle,
  } = props;
  if (!deviceConfig?.showToggle || label === undefined) return null;

  return (
    <SidebarToggle
      className={className}
      collapsed={collapsed}
      collapseLabel={collapseLabel}
      expandLabel={expandLabel}
      label={label}
      onToggle={onToggle}
    />
  );
};
