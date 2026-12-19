import { INPUT_DATE_RANGE_PRESET } from "../constants/input.dateRangePreset";
import {
  INPUT_DATE_PRESET_LAST_7_DAYS,
  INPUT_DATE_PRESET_LAST_MONTH,
  INPUT_DATE_PRESET_YESTERDAY,
  INPUT_DATE_PRESET_LAST_30_DAYS,
  INPUT_DATE_PRESET_THIS_WEEK,
  INPUT_DATE_PRESET_QUARTER_TO_DATE,
  INPUT_DATE_PRESET_YEAR_TO_DATE,
  INPUT_DATE_PRESET_LAST_YEAR,
  INPUT_DATE_PRESET_THIS_MONTH,
  INPUT_DATE_PRESET_TODAY,
} from "../constants/input.text";
import type { DateRangePreset, DateRangeValue } from "../types/input.props";
import { getDateInputIsoValue, getDateInputTimestamp } from "./dateInput.calendar";

const getTimestamp = (date: Date): number => {
  return getDateInputTimestamp(getDateInputIsoValue(date));
};

const getTodayRange = (today: Date): Omit<DateRangeValue, "presetId"> => {
  const value = getTimestamp(today);

  return { startDate: value, endDate: value };
};

const getLastSevenDaysRange = (today: Date): Omit<DateRangeValue, "presetId"> => {
  const endDate = getTimestamp(today);
  const start = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 6);

  return { startDate: getTimestamp(start), endDate };
};

const getThisMonthRange = (today: Date): Omit<DateRangeValue, "presetId"> => {
  const start = new Date(today.getFullYear(), today.getMonth(), 1);

  return { startDate: getTimestamp(start), endDate: getTimestamp(today) };
};

const getLastMonthRange = (today: Date): Omit<DateRangeValue, "presetId"> => {
  const start = new Date(today.getFullYear(), today.getMonth() - 1, 1);
  const end = new Date(today.getFullYear(), today.getMonth(), 0);

  return { startDate: getTimestamp(start), endDate: getTimestamp(end) };
};

const getYesterdayRange = (today: Date): Omit<DateRangeValue, "presetId"> => {
  const yesterday = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 1);
  const value = getTimestamp(yesterday);
  return { startDate: value, endDate: value };
};

const getLastThirtyDaysRange = (today: Date): Omit<DateRangeValue, "presetId"> => {
  const start = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 29);
  return { startDate: getTimestamp(start), endDate: getTimestamp(today) };
};

const getThisWeekRange = (today: Date): Omit<DateRangeValue, "presetId"> => {
  const start = new Date(today.getFullYear(), today.getMonth(), today.getDate() - today.getDay());
  return { startDate: getTimestamp(start), endDate: getTimestamp(today) };
};

const getQuarterToDateRange = (today: Date): Omit<DateRangeValue, "presetId"> => {
  const quarterStartMonth = Math.floor(today.getMonth() / 3) * 3;
  const start = new Date(today.getFullYear(), quarterStartMonth, 1);
  return { startDate: getTimestamp(start), endDate: getTimestamp(today) };
};

const getYearToDateRange = (today: Date): Omit<DateRangeValue, "presetId"> => {
  const start = new Date(today.getFullYear(), 0, 1);
  return { startDate: getTimestamp(start), endDate: getTimestamp(today) };
};

const getLastYearRange = (today: Date): Omit<DateRangeValue, "presetId"> => {
  const start = new Date(today.getFullYear() - 1, 0, 1);
  const end = new Date(today.getFullYear() - 1, 11, 31);
  return { startDate: getTimestamp(start), endDate: getTimestamp(end) };
};

export const INPUT_DATE_RANGE_PRESETS: readonly DateRangePreset[] = [
  { id: INPUT_DATE_RANGE_PRESET.TODAY, label: INPUT_DATE_PRESET_TODAY, getValue: getTodayRange },
  { id: INPUT_DATE_RANGE_PRESET.YESTERDAY, label: INPUT_DATE_PRESET_YESTERDAY, getValue: getYesterdayRange },
  { id: INPUT_DATE_RANGE_PRESET.LAST_7_DAYS, label: INPUT_DATE_PRESET_LAST_7_DAYS, getValue: getLastSevenDaysRange },
  { id: INPUT_DATE_RANGE_PRESET.LAST_30_DAYS, label: INPUT_DATE_PRESET_LAST_30_DAYS, getValue: getLastThirtyDaysRange },
  { id: INPUT_DATE_RANGE_PRESET.THIS_WEEK, label: INPUT_DATE_PRESET_THIS_WEEK, getValue: getThisWeekRange },
  { id: INPUT_DATE_RANGE_PRESET.THIS_MONTH, label: INPUT_DATE_PRESET_THIS_MONTH, getValue: getThisMonthRange },
  { id: INPUT_DATE_RANGE_PRESET.LAST_MONTH, label: INPUT_DATE_PRESET_LAST_MONTH, getValue: getLastMonthRange },
  { id: INPUT_DATE_RANGE_PRESET.QUARTER_TO_DATE, label: INPUT_DATE_PRESET_QUARTER_TO_DATE, getValue: getQuarterToDateRange },
  { id: INPUT_DATE_RANGE_PRESET.YEAR_TO_DATE, label: INPUT_DATE_PRESET_YEAR_TO_DATE, getValue: getYearToDateRange },
  { id: INPUT_DATE_RANGE_PRESET.LAST_YEAR, label: INPUT_DATE_PRESET_LAST_YEAR, getValue: getLastYearRange },
];
