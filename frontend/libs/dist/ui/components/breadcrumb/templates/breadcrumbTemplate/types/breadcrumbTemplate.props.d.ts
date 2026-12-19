import type React from "react";
export interface BreadcrumbTemplateProps extends Omit<React.ComponentProps<"nav">, "aria-label"> {
    children: React.ReactNode;
    label: string;
}
