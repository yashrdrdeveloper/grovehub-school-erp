import type React from "react";
export interface CountryPickerTriggerProps {
    currentLabel: string;
    disabled: boolean;
    label: string;
    trigger?: React.ReactElement | undefined;
    className?: string | undefined;
}
