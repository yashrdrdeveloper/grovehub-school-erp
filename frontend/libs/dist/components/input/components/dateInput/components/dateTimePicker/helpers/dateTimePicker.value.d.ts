import type { DatePickerCalendarValue } from "../../../../../types/input.props";
export declare const getDateTimePickerCalendarValue: (date: string | null) => DatePickerCalendarValue;
export declare const getDateTimePickerDateValue: (timestamp: number | undefined) => string | null;
export declare const getDateTimePickerTimeValue: (timestamp: number | undefined) => string;
export declare const getDateTimePickerTimestamp: (dateValue: string, timeValue: string) => number;
export declare const getDateTimePickerDisplayValue: (timestamp: number | undefined) => string;
