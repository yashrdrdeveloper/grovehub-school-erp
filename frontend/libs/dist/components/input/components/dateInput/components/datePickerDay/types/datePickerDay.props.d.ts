import type { DatePickerCalendarValue } from "../../../../../types/input.props";
import type { InputDatePickerMode } from "../../../../../constants/types/input.datePickerMode";
export interface DatePickerDayProps {
    date: Date | null;
    index: number;
    mode: InputDatePickerMode;
    value: DatePickerCalendarValue;
    minDate?: string | undefined;
    maxDate?: string | undefined;
    onDateSelect: (date: string) => void;
}
