import { BREAKPOINT_TYPE } from "../../../../../../../hooks/useBreakpoint";
import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import { DATE_PICKER_DESKTOP_CONFIG } from "./config/datePicker.desktop";
import { DATE_PICKER_LARGE_CONFIG } from "./config/datePicker.large";
import { DATE_PICKER_MOBILE_CONFIG } from "./config/datePicker.mobile";
import { DATE_PICKER_TABLET_CONFIG } from "./config/datePicker.tablet";
import type { DatePickerDeviceConfig } from "./config/types/datePicker.deviceConfig";

export const DATE_PICKER_DEVICE_CONFIG: Record<BreakpointType, DatePickerDeviceConfig> = {
  [BREAKPOINT_TYPE.MOBILE]: DATE_PICKER_MOBILE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: DATE_PICKER_TABLET_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: DATE_PICKER_DESKTOP_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: DATE_PICKER_LARGE_CONFIG,
};
