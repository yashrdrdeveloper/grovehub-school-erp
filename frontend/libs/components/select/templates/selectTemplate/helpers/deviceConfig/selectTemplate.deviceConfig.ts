import { BREAKPOINT_TYPE } from "../../../../../../hooks/useBreakpoint";
import type { BreakpointType } from "../../../../../../hooks/useBreakpoint";
import { SELECT_TEMPLATE_DESKTOP_CONFIG } from "./config/selectTemplate.desktop";
import { SELECT_TEMPLATE_LARGE_CONFIG } from "./config/selectTemplate.large";
import { SELECT_TEMPLATE_MOBILE_CONFIG } from "./config/selectTemplate.mobile";
import { SELECT_TEMPLATE_TABLET_CONFIG } from "./config/selectTemplate.tablet";
import type { SelectTemplateDeviceConfig } from "./config/types/selectTemplate.deviceConfig";

export const SELECT_TEMPLATE_DEVICE_CONFIG: Record<
  BreakpointType,
  SelectTemplateDeviceConfig
> = {
  [BREAKPOINT_TYPE.MOBILE]: SELECT_TEMPLATE_MOBILE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: SELECT_TEMPLATE_TABLET_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: SELECT_TEMPLATE_DESKTOP_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: SELECT_TEMPLATE_LARGE_CONFIG,
};
