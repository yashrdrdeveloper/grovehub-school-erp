import _constant from "lodash/constant";
import _map from "lodash/map";
import _partial from "lodash/partial";
import _range from "lodash/range";
import type {
  GetDateInputCalendarDays,
  GetDateInputDate,
  GetDateInputIsoValue,
  GetDateInputIsoValueFromTimestamp,
  GetDateInputTimestamp,
  GetDateInputMonthKey,
  GetDateInputMonthOffset,
  IsDateInputRangeComplete,
} from "./types/dateInput.calendar";

export const getDateInputIsoValue: GetDateInputIsoValue = (date) => {
  const year = date.getFullYear();
  const month = `${date.getMonth() + 1}`.padStart(2, "0");
  const day = `${date.getDate()}`.padStart(2, "0");

  return `${year}-${month}-${day}`;
};

export const getDateInputDate: GetDateInputDate = (value) => {
  const dateParts = value.split("-");
  const year = Number(dateParts[0] ?? 0);
  const month = Number(dateParts[1] ?? 1);
  const day = Number(dateParts[2] ?? 1);

  return new Date(year, month - 1, day);
};

export const getDateInputTimestamp: GetDateInputTimestamp = (value) => {
  const dateParts = value.split("-");
  const year = Number(dateParts[0] ?? 0);
  const month = Number(dateParts[1] ?? 1);
  const day = Number(dateParts[2] ?? 1);

  return Date.UTC(year, month - 1, day);
};

export const getDateInputIsoValueFromTimestamp: GetDateInputIsoValueFromTimestamp = (value) => {
  const date = new Date(value);
  const year = date.getUTCFullYear();
  const month = `${date.getUTCMonth() + 1}`.padStart(2, "0");
  const day = `${date.getUTCDate()}`.padStart(2, "0");

  return `${year}-${month}-${day}`;
};

export const getDateInputCalendarDays: GetDateInputCalendarDays = (month) => {
  const year = month.getFullYear();
  const monthIndex = month.getMonth();
  const firstDay = new Date(year, monthIndex, 1);
  const daysInMonth = new Date(year, monthIndex + 1, 0).getDate();
  const leadingDays = _range(firstDay.getDay());
  const getMonthDay = _partial(getDateInputCalendarDay, year, monthIndex);
  const monthDays = _map(_range(1, daysInMonth + 1), getMonthDay);
  const getEmptyCalendarDay = _constant<Date | null>(null);

  return [..._map(leadingDays, getEmptyCalendarDay), ...monthDays];
};

export const getDateInputMonthOffset: GetDateInputMonthOffset = (
  date,
  offset,
) => {
  return new Date(date.getFullYear(), date.getMonth() + offset, 1);
};

export const isDateInputRangeComplete: IsDateInputRangeComplete = (value) => {
  return value.startDate !== null && value.endDate !== null;
};

export const getDateInputMonthKey: GetDateInputMonthKey = (date) => {
  const year = date.getFullYear();
  const month = `${date.getMonth() + 1}`.padStart(2, "0");

  return `${year}-${month}`;
};

const getDateInputCalendarDay = (
  year: number,
  monthIndex: number,
  day: number,
): Date => {
  return new Date(year, monthIndex, day);
};
