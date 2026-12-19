import type { DatePickerCalendarValue } from "../../../../../types/input.props";
import type { InputDatePickerMode } from "../../../../../constants/types/input.datePickerMode";
export interface DatePickerCalendarProps {
    showMonthTitle: boolean;
    month: Date;
    mode: InputDatePickerMode;
    value: DatePickerCalendarValue;
    minDate?: string | undefined;
    maxDate?: string | undefined;
    onDateSelect: (date: string) => void;
}
