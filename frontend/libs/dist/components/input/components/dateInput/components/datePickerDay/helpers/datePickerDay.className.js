import { DATE_PICKER_DAY_CLASSES, DATE_PICKER_RANGE_DAY_CLASSES, DATE_PICKER_SELECTED_DAY_CLASSES } from "../styles/datePickerDay.classes";
export const getDatePickerDayClassName = (isSelected, isInRange) => {
    if (isInRange) {
        return DATE_PICKER_RANGE_DAY_CLASSES;
    }
    if (isSelected) {
        return DATE_PICKER_SELECTED_DAY_CLASSES;
    }
    return DATE_PICKER_DAY_CLASSES;
};
