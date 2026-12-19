import { INPUT_DATE_PICKER_MODE } from "../../../../../../../constants/input.datePickerMode";
import { INPUT_DATE_RANGE_PRESET } from "../../../../../../../constants/input.dateRangePreset";
import { getDateInputDate } from "../../../../../../../helpers/dateInput.calendar";
import type {
  GetDatePickerInitialMonth,
  GetDatePickerPanelPresets,
  GetDatePickerPanelValue,
  GetDatePickerPresetValue,
  IsDatePickerRangeMode,
  GetNextDatePickerRangeValue,
} from "./types/datePickerValues.state";

export const getDatePickerInitialMonth: GetDatePickerInitialMonth = (value) => {
  if (value.startDate !== null) {
    return getDateInputDate(value.startDate);
  }

  return new Date();
};

export const getNextDatePickerRangeValue: GetNextDatePickerRangeValue = (
  value,
  date,
) => {
  if (value.startDate === null || value.endDate !== null) {
    return { startDate: date, endDate: null, presetId: INPUT_DATE_RANGE_PRESET.CUSTOM };
  }

  if (date < value.startDate) {
    return { startDate: date, endDate: value.startDate, presetId: INPUT_DATE_RANGE_PRESET.CUSTOM };
  }

  return { startDate: value.startDate, endDate: date, presetId: INPUT_DATE_RANGE_PRESET.CUSTOM };
};

export const getDatePickerPanelValue: GetDatePickerPanelValue = (
  mode,
  value,
  pendingValue,
) => {
  if (mode === INPUT_DATE_PICKER_MODE.SINGLE) {
    return value;
  }

  return pendingValue;
};

export const getDatePickerPanelPresets: GetDatePickerPanelPresets = (
  mode,
  presets,
) => {
  if (mode === INPUT_DATE_PICKER_MODE.SINGLE) {
    return [];
  }

  return presets;
};

export const isDatePickerRangeMode: IsDatePickerRangeMode = (mode) => {
  return mode === INPUT_DATE_PICKER_MODE.RANGE;
};

export const getDatePickerPresetValue: GetDatePickerPresetValue = (preset) => {
  return preset.getValue(new Date());
};
