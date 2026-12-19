import { BREAKPOINT_TYPE } from "../../../../../../../hooks/constants/breakpoint.type";
import type { BreakpointType } from "../../../../../../../hooks/constants/types/breakpoint.type";
import { DIALOG_TEMPLATE_DESKTOP_DEVICE_CONFIG } from "./config/dialogTemplate.desktop";
import { DIALOG_TEMPLATE_LARGE_DEVICE_CONFIG } from "./config/dialogTemplate.large";
import { DIALOG_TEMPLATE_MOBILE_DEVICE_CONFIG } from "./config/dialogTemplate.mobile";
import { DIALOG_TEMPLATE_TABLET_DEVICE_CONFIG } from "./config/dialogTemplate.tablet";
import type { DialogTemplateDeviceConfig } from "./config/types/dialogTemplate.deviceConfig";
import type { GetDialogTemplateDeviceConfig } from "./types/dialogTemplate.deviceConfig";

const DIALOG_TEMPLATE_DEVICE_CONFIG: Record<BreakpointType, DialogTemplateDeviceConfig> = {
  [BREAKPOINT_TYPE.MOBILE]: DIALOG_TEMPLATE_MOBILE_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: DIALOG_TEMPLATE_TABLET_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: DIALOG_TEMPLATE_DESKTOP_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: DIALOG_TEMPLATE_LARGE_DEVICE_CONFIG,
};

export const getDialogTemplateDeviceConfig: GetDialogTemplateDeviceConfig = (breakpoint) => {
  return DIALOG_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
