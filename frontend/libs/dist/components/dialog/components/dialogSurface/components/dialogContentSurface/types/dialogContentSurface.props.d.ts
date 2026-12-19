import type React from "react";
export interface DialogContentSurfaceProps {
    actions: React.ReactNode | undefined;
    children: React.ReactNode;
    closeLabel: string | undefined;
    contentClassName: string;
    description: string | undefined;
    onClose: () => void;
    title: string;
}
