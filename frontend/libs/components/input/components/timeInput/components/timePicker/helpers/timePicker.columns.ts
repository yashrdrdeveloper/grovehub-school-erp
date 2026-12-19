import _find from "lodash/find";
import _map from "lodash/map";
import _padStart from "lodash/padStart";
import _partial from "lodash/partial";
import _range from "lodash/range";
import _toString from "lodash/toString";
import _uniq from "lodash/uniq";
import {
  INPUT_TIME_HOUR_LABEL,
  INPUT_TIME_MINUTE_LABEL,
  INPUT_TIME_PERIOD_LABEL,
} from "../../../../../constants/input.text";
import type {
  TimePickerOption,
  TimePickerParts,
} from "../types/timePickerOption";
import type {
  GetTimePickerColumns,
  GetTimePickerDisplayValue,
  GetTimePickerParts,
  TimePickerColumn,
  TimePickerColumnOption,
} from "./types/timePicker.columns";

export const getTimePickerParts: GetTimePickerParts = (value) => {
  const timeParts = value.split(":");
  const hour24 = Number(timeParts[0] ?? "0");
  const minute = _padStart(timeParts[1] ?? "00", 2, "0");
  const hour12 = hour24 % 12 || 12;
  const hour = _padStart(_toString(hour12), 2, "0");
  const period = hour24 >= 12 ? "PM" : "AM";

  return { hour, minute, period };
};

export const getTimePickerDisplayValue: GetTimePickerDisplayValue = (value) => {
  if (value.length === 0) return value;
  const parts = getTimePickerParts(value);
  return `${parts.hour}:${parts.minute} ${parts.period}`;
};

export const getTimePickerColumns: GetTimePickerColumns = (options, parts) => {
  const renderHourOption = _partial(getHourOption, options, parts);
  const hours = _map(_range(1, 13), renderHourOption);
  const minutes = getMinuteOptions(options, parts);
  const renderPeriodOption = _partial(getPeriodOption, options, parts);
  const periods = _map(["AM", "PM"] as const, renderPeriodOption);
  const columns: readonly TimePickerColumn[] = [
    { label: INPUT_TIME_HOUR_LABEL, options: hours, selectedValue: parts.hour },
    {
      label: INPUT_TIME_MINUTE_LABEL,
      options: minutes,
      selectedValue: parts.minute,
    },
    {
      label: INPUT_TIME_PERIOD_LABEL,
      options: periods,
      selectedValue: parts.period,
    },
  ];

  return columns;
};

const getHourOption = (
  options: readonly TimePickerOption[],
  currentParts: TimePickerParts,
  hourValue: number,
): TimePickerColumnOption => {
  const hour = _padStart(_toString(hourValue), 2, "0");
  const candidate = getTimeCandidate(options, { ...currentParts, hour });
  const fallback = getTimeCandidateForHour(options, hour, currentParts.period);
  const value = candidate ?? fallback;

  return {
    label: hour,
    selected: hour === currentParts.hour,
    disabled: value === undefined,
    value: value ?? "",
  };
};

const getMinuteOptions = (
  options: readonly TimePickerOption[],
  parts: TimePickerParts,
): readonly TimePickerColumnOption[] => {
  const minuteValues = _uniq(_map(options, getOptionMinute));
  const renderMinuteOption = _partial(getMinuteOption, options, parts);
  return _map(minuteValues, renderMinuteOption);
};

const getMinuteOption = (
  options: readonly TimePickerOption[],
  parts: TimePickerParts,
  minute: string,
): TimePickerColumnOption => {
  const value = getTimeCandidate(options, { ...parts, minute });
  return {
    label: minute,
    selected: minute === parts.minute,
    disabled: value === undefined,
    value: value ?? "",
  };
};

const getPeriodOption = (
  options: readonly TimePickerOption[],
  currentParts: TimePickerParts,
  period: TimePickerParts["period"],
): TimePickerColumnOption => {
  const candidate = getTimeCandidate(options, { ...currentParts, period });
  const fallback = getTimeCandidateForHour(options, currentParts.hour, period);
  const value = candidate ?? fallback;

  return {
    label: period,
    selected: period === currentParts.period,
    disabled: value === undefined,
    value: value ?? "",
  };
};

const getOptionMinute = (option: TimePickerOption): string => {
  return getTimePickerParts(option.value).minute;
};

const getTimeCandidate = (
  options: readonly TimePickerOption[],
  requestedParts: TimePickerParts,
): string | undefined => {
  const matchesRequestedParts = getTimePickerPartsMatcher(requestedParts);
  const matchingOption = _find(options, matchesRequestedParts);
  return matchingOption?.value;
};

const getTimeCandidateForHour = (
  options: readonly TimePickerOption[],
  hour: string,
  period: TimePickerParts["period"],
): string | undefined => {
  const matchesHourAndPeriod = getTimePickerHourAndPeriodMatcher(hour, period);
  const matchingOption = _find(options, matchesHourAndPeriod);

  return matchingOption?.value;
};

const getTimePickerPartsMatcher = (
  requestedParts: TimePickerParts,
): ((option: TimePickerOption) => boolean) => {
  return (option) => matchesTimeParts(option, requestedParts);
};

const getTimePickerHourAndPeriodMatcher = (
  hour: string,
  period: TimePickerParts["period"],
): ((option: TimePickerOption) => boolean) => {
  return (option) => isTimePickerHourAndPeriod(option, hour, period);
};

const matchesTimeParts = (
  option: TimePickerOption,
  requestedParts: TimePickerParts,
): boolean => {
  const optionParts = getTimePickerParts(option.value);
  return (
    optionParts.hour === requestedParts.hour &&
    optionParts.minute === requestedParts.minute &&
    optionParts.period === requestedParts.period
  );
};

const isTimePickerHourAndPeriod = (
  option: TimePickerOption,
  hour: string,
  period: TimePickerParts["period"],
): boolean => {
  const parts = getTimePickerParts(option.value);
  return parts.hour === hour && parts.period === period;
};
