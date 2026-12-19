import type React from "react";
export interface DialogContentSurfaceProps {
    actions: React.ReactNode | undefined;
    children: React.ReactNode;
    contentClassName: string;
    description: string | undefined;
    title: string;
}
