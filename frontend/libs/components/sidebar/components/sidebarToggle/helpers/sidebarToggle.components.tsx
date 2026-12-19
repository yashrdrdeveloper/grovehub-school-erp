import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
import type { SidebarToggleProps } from "../types/sidebarToggle.props";
import type { SidebarToggleRenderProps } from "./types/sidebarToggle.components";

export const getSidebarToggleProps = (props: SidebarToggleProps): SidebarToggleRenderProps => {
  const { collapsed, collapseLabel, expandLabel, label } = props;
  const icon = collapsed ? (
    <PanelLeftOpen aria-hidden="true" className="size-4" />
  ) : (
    <PanelLeftClose aria-hidden="true" className="size-4" />
  );
  const toggleLabel = collapsed ? (expandLabel ?? label) : (collapseLabel ?? label);

  return { icon, label: toggleLabel };
};
