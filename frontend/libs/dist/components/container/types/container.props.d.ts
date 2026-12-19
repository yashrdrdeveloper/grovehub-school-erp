import type React from "react";
import type { LayoutAlign, LayoutJustify, SpacingSize } from "./layout.props";
import type { ContainerWidth } from "../constants/types/container.width";
import type { ContainerType } from "../constants/types/container.type";
export interface ContainerProps extends React.HTMLAttributes<HTMLElement> {
    children?: React.ReactNode;
    type?: ContainerType;
    width?: ContainerWidth;
    direction?: "row" | "column";
    align?: LayoutAlign;
    justify?: LayoutJustify;
    gap?: SpacingSize;
    wrap?: boolean;
    columns?: 1 | 2 | 3 | 4;
    label?: string;
}
