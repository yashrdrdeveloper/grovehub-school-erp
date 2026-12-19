import type React from "react";
import { SidebarTemplate } from "./templates/sidebarTemplate";
import type { SidebarProps } from "./types/sidebar.props";

export const Sidebar: React.FC<SidebarProps> = (props) => {
  return <SidebarTemplate {...props} />;
};
