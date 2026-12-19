import type { DatePickerCalendarValue } from "../../../../../../types/input.props";
import type { InputDatePickerMode } from "../../../../../../constants/types/input.datePickerMode";

export type GetDatePickerDisplayValue = (
  mode: InputDatePickerMode,
  value: DatePickerCalendarValue,
) => string;
