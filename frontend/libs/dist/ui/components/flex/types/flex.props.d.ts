import type React from "react";
import type { LayoutAlign, LayoutJustify, SpacingSize } from "../../types/layout.props";
export interface FlexProps extends React.HTMLAttributes<HTMLDivElement> {
    children?: React.ReactNode;
    direction?: "row" | "column";
    align?: LayoutAlign;
    justify?: LayoutJustify;
    gap?: SpacingSize;
    wrap?: boolean;
}
