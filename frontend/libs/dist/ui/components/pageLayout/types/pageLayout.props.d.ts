import type React from "react";
export interface PageLayoutProps extends React.HTMLAttributes<HTMLElement> {
    children: React.ReactNode;
    width?: "sm" | "md" | "lg" | "full";
}
