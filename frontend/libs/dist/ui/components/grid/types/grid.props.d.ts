import type React from "react";
import type { SpacingSize } from "../../types/layout.props";
export interface GridProps extends React.HTMLAttributes<HTMLDivElement> {
    children?: React.ReactNode;
    columns?: 1 | 2 | 3 | 4;
    gap?: SpacingSize;
}
