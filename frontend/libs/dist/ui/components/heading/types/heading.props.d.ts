import type React from "react";
export interface HeadingProps extends React.HTMLAttributes<HTMLHeadingElement> {
    children: React.ReactNode;
    level: 1 | 2 | 3 | 4 | 5 | 6;
}
