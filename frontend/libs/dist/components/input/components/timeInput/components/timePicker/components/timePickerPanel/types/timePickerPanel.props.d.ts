import type { TimePickerOption } from "../../../types/timePickerOption";
export interface TimePickerPanelProps {
    options: readonly TimePickerOption[];
    value: string;
    onValueChange: (value: string) => void;
    onDone: () => void;
}
