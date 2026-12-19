import type React from "react";
import type { LinkProps } from "../../../../../link";
export interface SidebarItemRenderProps {
    label: React.ReactNode;
    linkProps: Omit<LinkProps, "children">;
}
