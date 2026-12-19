import { BREAKPOINT_TYPE } from "../../../../../../hooks/useBreakpoint";
import type { BreakpointType } from "../../../../../../hooks/useBreakpoint";
import { ICON_TEMPLATE_DESKTOP_DEVICE_CONFIG } from "./config/iconTemplate.desktop";
import { ICON_TEMPLATE_LARGE_DEVICE_CONFIG } from "./config/iconTemplate.large";
import { ICON_TEMPLATE_MOBILE_DEVICE_CONFIG } from "./config/iconTemplate.mobile";
import { ICON_TEMPLATE_TABLET_DEVICE_CONFIG } from "./config/iconTemplate.tablet";
import type { IconTemplateDeviceConfig } from "./config/types/iconTemplate.deviceConfig";
import type { GetIconTemplateDeviceConfig } from "./types/iconTemplate.deviceConfig";

const ICON_TEMPLATE_DEVICE_CONFIG: Record<BreakpointType, IconTemplateDeviceConfig> = {
  [BREAKPOINT_TYPE.MOBILE]: ICON_TEMPLATE_MOBILE_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: ICON_TEMPLATE_TABLET_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: ICON_TEMPLATE_DESKTOP_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: ICON_TEMPLATE_LARGE_DEVICE_CONFIG,
};

export const getIconTemplateDeviceConfig: GetIconTemplateDeviceConfig = (breakpoint) => {
  return ICON_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
