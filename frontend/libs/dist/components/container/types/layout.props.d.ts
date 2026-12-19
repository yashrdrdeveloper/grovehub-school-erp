import type React from "react";
export type SpacingSize = "none" | "xs" | "sm" | "md" | "lg" | "xl";
export type LayoutAlign = "start" | "center" | "end" | "stretch";
export type LayoutJustify = "start" | "center" | "end" | "between";
export interface LayoutProps extends React.HTMLAttributes<HTMLElement> {
    children?: React.ReactNode;
    gap?: SpacingSize;
}
