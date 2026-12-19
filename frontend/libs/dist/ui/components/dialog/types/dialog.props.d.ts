import type React from "react";
export interface DialogProps {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    title: string;
    description?: string;
    children: React.ReactNode;
    actions?: React.ReactNode;
    trigger?: React.ReactElement;
    contentClassName?: string;
}
