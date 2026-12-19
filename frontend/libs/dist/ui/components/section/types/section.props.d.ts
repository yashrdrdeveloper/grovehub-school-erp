import type React from "react";
export interface SectionProps extends React.HTMLAttributes<HTMLElement> {
    children?: React.ReactNode;
    label?: string;
}
