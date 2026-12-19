import type {
  DateRangePreset,
  DatePickerCalendarValue,
  DateRangeValue,
} from "../../../../../../../../types/input.props";
import type { InputDatePickerMode } from "../../../../../../../../constants/types/input.datePickerMode";

export type GetDatePickerInitialMonth = (value: DatePickerCalendarValue) => Date;

export type GetNextDatePickerRangeValue = (
  value: DatePickerCalendarValue,
  date: string,
) => DatePickerCalendarValue;

export type GetDatePickerPanelValue = (
  mode: InputDatePickerMode,
  value: DatePickerCalendarValue,
  pendingValue: DatePickerCalendarValue,
) => DatePickerCalendarValue;

export type GetDatePickerPanelPresets = (
  mode: InputDatePickerMode,
  presets: readonly DateRangePreset[],
) => readonly DateRangePreset[];

export type IsDatePickerRangeMode = (mode: InputDatePickerMode) => boolean;

export type GetDatePickerPresetValue = (
  preset: DateRangePreset,
) => Omit<DateRangeValue, "presetId">;
