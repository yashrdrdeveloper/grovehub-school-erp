import { BREAKPOINT_TYPE } from "../../../../../../../hooks/constants/breakpoint.type";
import type { BreakpointType } from "../../../../../../../hooks/constants/types/breakpoint.type";
import { BUTTON_TEMPLATE_DESKTOP_DEVICE_CONFIG } from "./config/buttonTemplate.desktop";
import { BUTTON_TEMPLATE_MOBILE_DEVICE_CONFIG } from "./config/buttonTemplate.mobile";
import { BUTTON_TEMPLATE_TABLET_DEVICE_CONFIG } from "./config/buttonTemplate.tablet";
import type { ButtonTemplateDeviceConfig } from "./config/types/buttonTemplate.deviceConfig";
import type { GetButtonTemplateDeviceConfig } from "./types/buttonTemplate.deviceConfig";

const BUTTON_TEMPLATE_DEVICE_CONFIG: Record<BreakpointType, ButtonTemplateDeviceConfig> = {
  [BREAKPOINT_TYPE.MOBILE]: BUTTON_TEMPLATE_MOBILE_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: BUTTON_TEMPLATE_TABLET_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: BUTTON_TEMPLATE_DESKTOP_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: BUTTON_TEMPLATE_DESKTOP_DEVICE_CONFIG,
};

export const getButtonTemplateDeviceConfig: GetButtonTemplateDeviceConfig = (breakpoint) => {
  return BUTTON_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
