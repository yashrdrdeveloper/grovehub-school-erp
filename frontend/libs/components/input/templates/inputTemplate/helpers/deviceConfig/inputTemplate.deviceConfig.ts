import { BREAKPOINT_TYPE } from "../../../../../../hooks/useBreakpoint";
import type { BreakpointType } from "../../../../../../hooks/useBreakpoint";
import { INPUT_TEMPLATE_DESKTOP_CONFIG } from "./config/inputTemplate.desktop";
import { INPUT_TEMPLATE_LARGE_CONFIG } from "./config/inputTemplate.large";
import { INPUT_TEMPLATE_MOBILE_CONFIG } from "./config/inputTemplate.mobile";
import { INPUT_TEMPLATE_TABLET_CONFIG } from "./config/inputTemplate.tablet";
import type { InputTemplateDeviceConfig } from "./config/types/inputTemplate.deviceConfig";

export const INPUT_TEMPLATE_DEVICE_CONFIG: Record<
  BreakpointType,
  InputTemplateDeviceConfig
> = {
  [BREAKPOINT_TYPE.MOBILE]: INPUT_TEMPLATE_MOBILE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: INPUT_TEMPLATE_TABLET_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: INPUT_TEMPLATE_DESKTOP_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: INPUT_TEMPLATE_LARGE_CONFIG,
};
