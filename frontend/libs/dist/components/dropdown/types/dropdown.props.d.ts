import type React from "react";
export interface DropdownAction {
    id: string;
    label: string;
    onSelect: () => void;
    disabled?: boolean;
    destructive?: boolean;
}
export interface DropdownProps {
    trigger: React.ReactElement;
    actions?: readonly DropdownAction[];
    content?: React.ReactNode | undefined;
    contentClassName?: string | undefined;
    contentAlignOffset?: number | undefined;
    label: string;
    open?: boolean;
    onOpenChange?: (open: boolean) => void;
}
