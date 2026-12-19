import { BREAKPOINT_TYPE } from "../../../../../../../hooks/constants/breakpoint.type";
import type { BreakpointType } from "../../../../../../../hooks/constants/types/breakpoint.type";
import { BREADCRUMB_TEMPLATE_DESKTOP_DEVICE_CONFIG } from "./config/breadcrumbTemplate.desktop";
import { BREADCRUMB_TEMPLATE_MOBILE_DEVICE_CONFIG } from "./config/breadcrumbTemplate.mobile";
import { BREADCRUMB_TEMPLATE_TABLET_DEVICE_CONFIG } from "./config/breadcrumbTemplate.tablet";
import type { BreadcrumbTemplateDeviceConfig } from "./config/types/breadcrumbTemplate.deviceConfig";
import type { GetBreadcrumbTemplateDeviceConfig } from "./types/breadcrumbTemplate.deviceConfig";

const BREADCRUMB_TEMPLATE_DEVICE_CONFIG: Record<BreakpointType, BreadcrumbTemplateDeviceConfig> = {
  [BREAKPOINT_TYPE.MOBILE]: BREADCRUMB_TEMPLATE_MOBILE_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: BREADCRUMB_TEMPLATE_TABLET_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: BREADCRUMB_TEMPLATE_DESKTOP_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: BREADCRUMB_TEMPLATE_DESKTOP_DEVICE_CONFIG,
};

export const getBreadcrumbTemplateDeviceConfig: GetBreadcrumbTemplateDeviceConfig = (breakpoint) => {
  return BREADCRUMB_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
