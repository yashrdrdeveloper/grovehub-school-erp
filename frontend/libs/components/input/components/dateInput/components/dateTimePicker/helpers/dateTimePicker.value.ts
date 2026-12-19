import { INPUT_DATE_RANGE_PRESET } from "../../../../../constants/input.dateRangePreset";
import type { DatePickerCalendarValue } from "../../../../../types/input.props";

export const getDateTimePickerCalendarValue = (
  date: string | null,
): DatePickerCalendarValue => ({
  endDate: null,
  presetId: INPUT_DATE_RANGE_PRESET.CUSTOM,
  startDate: date,
});

export const getDateTimePickerDateValue = (
  timestamp: number | undefined,
): string | null => {
  if (timestamp === undefined) return null;
  const date = new Date(timestamp);
  const year = `${date.getFullYear()}`;
  const month = `${date.getMonth() + 1}`.padStart(2, "0");
  const day = `${date.getDate()}`.padStart(2, "0");
  return `${year}-${month}-${day}`;
};

export const getDateTimePickerTimeValue = (
  timestamp: number | undefined,
): string => {
  if (timestamp === undefined) return "09:00";
  const date = new Date(timestamp);
  const hour = `${date.getHours()}`.padStart(2, "0");
  const minute = `${date.getMinutes()}`.padStart(2, "0");
  return `${hour}:${minute}`;
};

export const getDateTimePickerTimestamp = (
  dateValue: string,
  timeValue: string,
): number => {
  const [year = 1970, month = 1, day = 1] = getNumberParts(dateValue, "-");
  const [hours = 0, minutes = 0] = getNumberParts(timeValue, ":");
  return new Date(year, month - 1, day, hours, minutes).getTime();
};

export const getDateTimePickerDisplayValue = (
  timestamp: number | undefined,
): string => {
  if (timestamp === undefined) return "";
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: "short",
    timeStyle: "short",
  }).format(timestamp);
};

const getNumberParts = (value: string, separator: string): number[] => {
  return value.split(separator).map(Number);
};
