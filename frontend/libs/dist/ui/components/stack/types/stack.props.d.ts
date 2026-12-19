import type React from "react";
import type { SpacingSize } from "../../types/layout.props";
export interface StackProps extends React.HTMLAttributes<HTMLDivElement> {
    children?: React.ReactNode;
    gap?: SpacingSize;
    align?: "start" | "center" | "end" | "stretch";
}
