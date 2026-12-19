import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { CONTAINER_TYPE, Container } from "../../../../../container";
import { TEXT_AS, TEXT_SIZE, TEXT_TONE, Text } from "../../../../../text";
import { getFormattedDate } from "../../../../../../utils/localization/getFormattedDate";
import { getDateInputCalendarDays } from "../../../../helpers/dateInput.calendar";
import { getDatePickerCalendarDays, getDatePickerCalendarWeekdays, } from "./helpers/datePickerCalendar.components";
import { DATE_PICKER_CALENDAR_CLASSES, DATE_PICKER_DAYS_GRID_CLASSES, DATE_PICKER_MONTH_TITLE_CLASSES, } from "./styles/datePickerCalendar.classes";
export const DatePickerCalendar = (props) => {
    const { month, showMonthTitle } = props;
    const days = getDateInputCalendarDays(month);
    const monthLabel = getFormattedDate(month, {
        month: "long",
        year: "numeric",
    });
    const renderedWeekdays = getDatePickerCalendarWeekdays();
    const renderedDays = getDatePickerCalendarDays({ ...props, days });
    return (_jsxs(Container, { "aria-label": monthLabel, className: DATE_PICKER_CALENDAR_CLASSES, gap: "xs", type: CONTAINER_TYPE.STACK, children: [showMonthTitle && (_jsx(Text, { as: TEXT_AS.H3, className: DATE_PICKER_MONTH_TITLE_CLASSES, size: TEXT_SIZE.SMALL, tone: TEXT_TONE.PRIMARY, children: monthLabel })), _jsx(Container, { "aria-hidden": "true", className: DATE_PICKER_DAYS_GRID_CLASSES, children: renderedWeekdays }), _jsx(Container, { "aria-label": monthLabel, className: DATE_PICKER_DAYS_GRID_CLASSES, role: "group", children: renderedDays })] }));
};
