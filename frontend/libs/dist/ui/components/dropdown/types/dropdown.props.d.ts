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
    actions: readonly DropdownAction[];
    label: string;
}
