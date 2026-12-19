import type React from "react";
import { BUTTON_VARIANT } from "../../../button";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { IconButton } from "../../../iconButton/IconButton";
import { CONTROL_SIZE } from "../../../types/controlSize";
import type { SidebarProps } from "../../types/sidebar.props";
import { SIDEBAR_TOGGLE_ICON_CLASSES } from "../../styles/sidebarItem.classes";

export const SidebarToggle: React.FC<Pick<SidebarProps, "collapsed" | "collapseLabel" | "expandLabel" | "label" | "onToggle">> = (props) => {
  const { collapsed = false, collapseLabel, expandLabel, label, onToggle } = props;
  if (!onToggle) return null;
  let icon: React.ReactNode = <PanelLeftClose aria-hidden="true" className={SIDEBAR_TOGGLE_ICON_CLASSES} />;
  let buttonLabel = collapseLabel ?? label;
  if (collapsed) {
    icon = <PanelLeftOpen aria-hidden="true" className={SIDEBAR_TOGGLE_ICON_CLASSES} />;
    buttonLabel = expandLabel ?? label;
  }
  return <IconButton label={buttonLabel} onClick={onToggle} size={CONTROL_SIZE.MD} variant={BUTTON_VARIANT.GHOST}>{icon}</IconButton>;
};
