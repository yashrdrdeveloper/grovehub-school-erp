import type React from "react";
import type { ContainerWidth } from "../constants/types/container.width";
export interface ContainerProps extends React.HTMLAttributes<HTMLDivElement> {
    children?: React.ReactNode;
    width?: ContainerWidth;
}
