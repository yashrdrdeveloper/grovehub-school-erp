import { DATE_PICKER_DAY_CLASSES, DATE_PICKER_RANGE_DAY_CLASSES, DATE_PICKER_SELECTED_DAY_CLASSES } from "../styles/datePickerDay.classes";
import type { GetDatePickerDayClassName } from "./types/datePickerDay.className";

export const getDatePickerDayClassName: GetDatePickerDayClassName = (
  isSelected,
  isInRange,
) => {
  if (isInRange) {
    return DATE_PICKER_RANGE_DAY_CLASSES;
  }

  if (isSelected) {
    return DATE_PICKER_SELECTED_DAY_CLASSES;
  }

  return DATE_PICKER_DAY_CLASSES;
};
