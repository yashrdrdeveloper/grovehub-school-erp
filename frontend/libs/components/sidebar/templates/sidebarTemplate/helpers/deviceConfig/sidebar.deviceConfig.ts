import { BREAKPOINT_TYPE } from "../../../../../../hooks/useBreakpoint";
import type { BreakpointType } from "../../../../../../hooks/useBreakpoint";
import { SIDEBAR_DESKTOP_DEVICE_CONFIG } from "./config/sidebar.desktop";
import { SIDEBAR_LARGE_DEVICE_CONFIG } from "./config/sidebar.large";
import { SIDEBAR_MOBILE_DEVICE_CONFIG } from "./config/sidebar.mobile";
import { SIDEBAR_TABLET_DEVICE_CONFIG } from "./config/sidebar.tablet";
import type { SidebarDeviceConfig } from "./config/types/sidebar.deviceConfig";

const SIDEBAR_DEVICE_CONFIG: Record<BreakpointType, SidebarDeviceConfig> = {
  [BREAKPOINT_TYPE.MOBILE]: SIDEBAR_MOBILE_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: SIDEBAR_TABLET_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: SIDEBAR_DESKTOP_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: SIDEBAR_LARGE_DEVICE_CONFIG,
};

export const getSidebarDeviceConfig = (breakpoint: BreakpointType): SidebarDeviceConfig => {
  return SIDEBAR_DEVICE_CONFIG[breakpoint] ?? SIDEBAR_DESKTOP_DEVICE_CONFIG;
};
