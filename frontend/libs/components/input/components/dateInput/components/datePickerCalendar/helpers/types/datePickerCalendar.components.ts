import type React from "react";
import type { DatePickerCalendarProps } from "../../types/datePickerCalendar.props";

export type GetDatePickerCalendarWeekdays = () => readonly React.ReactElement[];

export interface GetDatePickerCalendarDaysInput
  extends DatePickerCalendarProps {
  days: readonly (Date | null)[];
}

export type GetDatePickerCalendarDays = (
  input: GetDatePickerCalendarDaysInput,
) => readonly React.ReactElement[];
