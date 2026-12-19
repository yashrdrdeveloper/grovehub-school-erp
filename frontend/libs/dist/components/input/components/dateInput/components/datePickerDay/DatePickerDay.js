import { jsx as _jsx } from "react/jsx-runtime";
import { Button } from "../../../../../button";
import { BUTTON_VARIANT } from "../../../../../button/constants/button.variant";
import { CONTROL_SIZE } from "../../../../../constants/controlSize";
import { getFormattedDate } from "../../../../../../utils/localization/getFormattedDate";
import { INPUT_DATE_PICKER_MODE } from "../../../../constants/input.datePickerMode";
import { getDateInputIsoValue } from "../../../../helpers/dateInput.calendar";
import { getDatePickerDayClassName } from "./helpers/datePickerDay.className";
import { DATE_PICKER_DAY_CLASSES } from "./styles/datePickerDay.classes";
export const DatePickerDay = (props) => {
    const { date, maxDate, minDate, mode, onDateSelect, value } = props;
    if (date === null) {
        return _jsx(Button, { "aria-hidden": "true", className: DATE_PICKER_DAY_CLASSES, disabled: true, size: CONTROL_SIZE.SM, tabIndex: -1, type: "button", variant: BUTTON_VARIANT.GHOST });
    }
    const dateValue = getDateInputIsoValue(date);
    const isSelected = dateValue === value.startDate || dateValue === value.endDate;
    const isInRange = mode === INPUT_DATE_PICKER_MODE.RANGE && value.startDate !== null && value.endDate !== null && dateValue > value.startDate && dateValue < value.endDate;
    const isDisabled = (minDate !== undefined && dateValue < minDate) || (maxDate !== undefined && dateValue > maxDate);
    const dayLabel = getFormattedDate(dateValue, { dateStyle: "full" });
    const className = getDatePickerDayClassName(isSelected, isInRange);
    const variant = getDatePickerDayVariant(isSelected);
    const handleClick = () => onDateSelect(dateValue);
    return _jsx(Button, { "aria-label": dayLabel, "aria-pressed": isSelected, className: className, disabled: isDisabled, onClick: handleClick, size: CONTROL_SIZE.SM, type: "button", variant: variant, children: date.getDate() });
};
const getDatePickerDayVariant = (isSelected) => {
    if (isSelected) {
        return BUTTON_VARIANT.PRIMARY;
    }
    return BUTTON_VARIANT.GHOST;
};
