export interface TimePickerOption {
    label: string;
    value: string;
    selected?: boolean;
    disabled?: boolean;
}
export interface TimePickerParts {
    hour: string;
    minute: string;
    period: "AM" | "PM";
}
