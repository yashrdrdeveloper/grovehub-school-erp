import type React from "react";
export interface CountryPickerOption {
    value: string;
    label: string;
}
export interface CountryPickerProps {
    value: string;
    options: readonly CountryPickerOption[];
    onValueChange: (value: string) => void;
    label?: string | undefined;
    triggerLabel?: string | undefined;
    className?: string | undefined;
    disabled?: boolean | undefined;
    trigger?: React.ReactElement | undefined;
}
