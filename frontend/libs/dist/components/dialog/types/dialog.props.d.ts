import type React from "react";
import type { DialogSide } from "../constants/types/dialog.side";
import type { DialogType } from "../constants/types/dialog.type";
export interface DialogProps {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    title: string;
    description?: string;
    children: React.ReactNode;
    actions?: React.ReactNode;
    trigger?: React.ReactElement;
    contentClassName?: string;
    closeLabel?: string;
    type?: DialogType;
    side?: DialogSide;
}
