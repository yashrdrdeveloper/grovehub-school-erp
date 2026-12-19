import type React from "react";
export interface TooltipProps {
    content: React.ReactNode;
    children: React.ReactElement;
    delayDuration?: number;
}
