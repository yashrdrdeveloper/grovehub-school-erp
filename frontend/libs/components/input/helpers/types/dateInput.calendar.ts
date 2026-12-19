import type { DatePickerCalendarValue } from "../../types/input.props";

export type GetDateInputIsoValue = (date: Date) => string;
export type GetDateInputDate = (value: string) => Date;
export type GetDateInputTimestamp = (value: string) => number;
export type GetDateInputIsoValueFromTimestamp = (value: number) => string;
export type GetDateInputCalendarDays = (
  month: Date,
) => readonly (Date | null)[];
export type GetDateInputMonthOffset = (date: Date, offset: number) => Date;
export type IsDateInputRangeComplete = (value: DatePickerCalendarValue) => boolean;
export type GetDateInputMonthKey = (date: Date) => string;
