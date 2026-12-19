import type { DatePickerCalendarValue } from "../../../../../../types/input.props";
import type { InputDatePickerMode } from "../../../../../../constants/types/input.datePickerMode";
import type { DatePickerProps } from "../../types/datePicker.props";
import type { DatePickerDeviceConfig } from "../../deviceConfig/config/types/datePicker.deviceConfig";

export type GetDatePickerLabel = (
  mode: InputDatePickerMode,
  ariaLabel: string | undefined,
) => string;

export type GetDatePickerCopyValue = (
  mode: InputDatePickerMode,
  value: DatePickerCalendarValue,
) => string;

export type GetDatePickerSurfaceClassName = (
  mode: DatePickerProps["mode"],
  deviceConfig: DatePickerDeviceConfig,
) => string;
