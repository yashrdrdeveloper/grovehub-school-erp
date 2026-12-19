import { BREAKPOINT_TYPE } from "../../../../../../../hooks/constants/breakpoint.type";
import type { BreakpointType } from "../../../../../../../hooks/constants/types/breakpoint.type";
import { TEXT_TEMPLATE_DESKTOP_DEVICE_CONFIG } from "./config/textTemplate.desktop";
import { TEXT_TEMPLATE_MOBILE_DEVICE_CONFIG } from "./config/textTemplate.mobile";
import { TEXT_TEMPLATE_TABLET_DEVICE_CONFIG } from "./config/textTemplate.tablet";
import type { TextTemplateDeviceConfig } from "./config/types/textTemplate.deviceConfig";
import type { GetTextTemplateDeviceConfig } from "./types/textTemplate.deviceConfig";

const TEXT_TEMPLATE_DEVICE_CONFIG: Record<BreakpointType, TextTemplateDeviceConfig> = {
  [BREAKPOINT_TYPE.MOBILE]: TEXT_TEMPLATE_MOBILE_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: TEXT_TEMPLATE_TABLET_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: TEXT_TEMPLATE_DESKTOP_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: TEXT_TEMPLATE_DESKTOP_DEVICE_CONFIG,
};

export const getTextTemplateDeviceConfig: GetTextTemplateDeviceConfig = (breakpoint) => {
  return TEXT_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
