import { getFormattedDate } from "../../../../../../../utils/localization/getFormattedDate";
import { INPUT_DATE_PICKER_MODE } from "../../../../../constants/input.datePickerMode";
import type { GetDatePickerDisplayValue } from "./types/datePicker.displayValue";

export const getDatePickerDisplayValue: GetDatePickerDisplayValue = (
  mode,
  value,
) => {
  if (mode === INPUT_DATE_PICKER_MODE.SINGLE && value.startDate !== null) {
    return getFormattedDate(value.startDate);
  }

  if (
    mode === INPUT_DATE_PICKER_MODE.RANGE &&
    value.startDate !== null &&
    value.endDate !== null
  ) {
    return `${getFormattedDate(value.startDate)} – ${getFormattedDate(value.endDate)}`;
  }

  if (mode === INPUT_DATE_PICKER_MODE.RANGE && value.startDate !== null) {
    return getFormattedDate(value.startDate);
  }

  return "";
};
