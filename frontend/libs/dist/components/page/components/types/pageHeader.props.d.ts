import type React from "react";
export interface PageHeaderProps extends React.HTMLAttributes<HTMLElement> {
    actions?: React.ReactNode;
    children?: React.ReactNode;
    description?: React.ReactNode;
    title?: string;
}
