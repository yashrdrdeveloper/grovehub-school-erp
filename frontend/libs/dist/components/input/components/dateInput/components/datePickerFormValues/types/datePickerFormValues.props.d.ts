import type { DatePickerCalendarValue } from "../../../../../types/input.props";
import type { InputDatePickerMode } from "../../../../../constants/types/input.datePickerMode";
export interface DatePickerFormValuesProps {
    mode: InputDatePickerMode;
    name?: string | undefined;
    disabled: boolean;
    value: DatePickerCalendarValue;
}
