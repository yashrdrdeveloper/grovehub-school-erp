import { INPUT_DATE_PICKER_MODE } from "../../../../../constants/input.datePickerMode";
import { getDateInputTimestamp } from "../../../../../helpers/dateInput.calendar";
import {
  INPUT_DATE_PICKER_LABEL,
  INPUT_DATE_RANGE_PICKER_LABEL,
} from "../../../../../constants/input.text";
import type {
  GetDatePickerCopyValue,
  GetDatePickerLabel,
  GetDatePickerSurfaceClassName,
} from "./types/datePicker.useCase";

export const getDatePickerLabel: GetDatePickerLabel = (mode, ariaLabel) => {
  if (ariaLabel !== undefined) {
    return ariaLabel;
  }

  if (mode === INPUT_DATE_PICKER_MODE.RANGE) {
    return __(INPUT_DATE_RANGE_PICKER_LABEL);
  }

  return __(INPUT_DATE_PICKER_LABEL);
};

export const getDatePickerCopyValue: GetDatePickerCopyValue = (
  mode,
  value,
) => {
  if (mode === INPUT_DATE_PICKER_MODE.SINGLE) {
    return value.startDate === null ? "" : `${getDateInputTimestamp(value.startDate)}`;
  }

  if (value.startDate === null || value.endDate === null) {
    return value.startDate === null ? "" : `${getDateInputTimestamp(value.startDate)}`;
  }

  return `${getDateInputTimestamp(value.startDate)} – ${getDateInputTimestamp(value.endDate)}`;
};

export const getDatePickerSurfaceClassName: GetDatePickerSurfaceClassName = (
  mode,
  deviceConfig,
) => {
  if (mode === INPUT_DATE_PICKER_MODE.RANGE) {
    return deviceConfig.rangeSurfaceClassName;
  }

  return deviceConfig.surfaceClassName;
};
