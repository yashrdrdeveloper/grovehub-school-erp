import type { TimePickerOption, TimePickerParts } from "../../types/timePickerOption";
export type GetTimePickerParts = (value: string) => TimePickerParts;
export type GetTimePickerDisplayValue = (value: string) => string;
export type GetTimePickerColumns = (options: readonly TimePickerOption[], parts: TimePickerParts) => readonly TimePickerColumn[];
export interface TimePickerColumn {
    label: string;
    options: readonly TimePickerColumnOption[];
    selectedValue: string;
}
export interface TimePickerColumnOption {
    label: string;
    selected: boolean;
    disabled: boolean;
    value: string;
}
