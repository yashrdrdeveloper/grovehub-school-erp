export interface TimePickerOptionProps {
    label: string;
    selected: boolean;
    value: string;
    disabled?: boolean | undefined;
    onSelect: (value: string) => void;
}
