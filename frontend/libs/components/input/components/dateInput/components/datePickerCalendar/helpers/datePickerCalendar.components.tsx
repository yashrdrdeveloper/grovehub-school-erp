import _map from "lodash/map";
import _partial from "lodash/partial";
import type React from "react";
import { TEXT_AS, TEXT_SIZE, TEXT_TONE, Text } from "../../../../../../text";
import { INPUT_DATE_WEEKDAY_LABELS } from "../../../../../constants/input.dateCalendar";
import { getDateInputIsoValue } from "../../../../../helpers/dateInput.calendar";
import { DatePickerDay } from "../../datePickerDay";
import {
  DATE_PICKER_WEEKDAY_CLASSES,
} from "../styles/datePickerCalendar.classes";
import type { DatePickerDayProps } from "../../datePickerDay/types/datePickerDay.props";
import type {
  GetDatePickerCalendarDays,
  GetDatePickerCalendarWeekdays,
} from "./types/datePickerCalendar.components";

export const getDatePickerCalendarWeekdays: GetDatePickerCalendarWeekdays = () => {
  return _map(INPUT_DATE_WEEKDAY_LABELS, renderDatePickerWeekday);
};

export const getDatePickerCalendarDays: GetDatePickerCalendarDays = (input) => {
  const { days, maxDate, minDate, mode, onDateSelect, value } = input;
  const renderDay = _partial(renderDatePickerDay, {
    maxDate,
    minDate,
    mode,
    onDateSelect,
    value,
  });

  return _map(days, renderDay);
};

const renderDatePickerWeekday = (
  weekday: (typeof INPUT_DATE_WEEKDAY_LABELS)[number],
): React.ReactElement => {
  return (
    <Text
      as={TEXT_AS.SPAN}
      className={DATE_PICKER_WEEKDAY_CLASSES}
      key={weekday}
      size={TEXT_SIZE.SMALL}
      tone={TEXT_TONE.MUTE}
    >
      {__(weekday)}
    </Text>
  );
};

const renderDatePickerDay = (
  sharedProps: Omit<DatePickerDayProps, "date" | "index">,
  date: Date | null,
  index: number,
): React.ReactElement => {
  const key = getDatePickerDayKey(date, index);

  return (
    <DatePickerDay
      {...sharedProps}
      date={date}
      index={index}
      key={key}
    />
  );
};

const getDatePickerDayKey = (date: Date | null, index: number): string => {
  if (date === null) {
    return `empty-${index}`;
  }

  return getDateInputIsoValue(date);
};
