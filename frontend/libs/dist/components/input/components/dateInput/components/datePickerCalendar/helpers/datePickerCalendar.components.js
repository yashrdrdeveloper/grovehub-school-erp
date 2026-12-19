import { createElement as _createElement } from "react";
import { jsx as _jsx } from "react/jsx-runtime";
import _map from "lodash/map";
import _partial from "lodash/partial";
import { TEXT_AS, TEXT_SIZE, TEXT_TONE, Text } from "../../../../../../text";
import { INPUT_DATE_WEEKDAY_LABELS } from "../../../../../constants/input.dateCalendar";
import { getDateInputIsoValue } from "../../../../../helpers/dateInput.calendar";
import { DatePickerDay } from "../../datePickerDay";
import { DATE_PICKER_WEEKDAY_CLASSES, } from "../styles/datePickerCalendar.classes";
export const getDatePickerCalendarWeekdays = () => {
    return _map(INPUT_DATE_WEEKDAY_LABELS, renderDatePickerWeekday);
};
export const getDatePickerCalendarDays = (input) => {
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
const renderDatePickerWeekday = (weekday) => {
    return (_jsx(Text, { as: TEXT_AS.SPAN, className: DATE_PICKER_WEEKDAY_CLASSES, size: TEXT_SIZE.SMALL, tone: TEXT_TONE.MUTE, children: __(weekday) }, weekday));
};
const renderDatePickerDay = (sharedProps, date, index) => {
    const key = getDatePickerDayKey(date, index);
    return (_createElement(DatePickerDay, { ...sharedProps, date: date, index: index, key: key }));
};
const getDatePickerDayKey = (date, index) => {
    if (date === null) {
        return `empty-${index}`;
    }
    return getDateInputIsoValue(date);
};
