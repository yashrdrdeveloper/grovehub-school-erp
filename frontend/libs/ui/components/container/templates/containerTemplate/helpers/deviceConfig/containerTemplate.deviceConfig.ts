import { BREAKPOINT_TYPE } from "../../../../../../../hooks/constants/breakpoint.type";
import type { BreakpointType } from "../../../../../../../hooks/constants/types/breakpoint.type";
import { CONTAINER_TEMPLATE_DESKTOP_CONFIG } from "./config/containerTemplate.desktop";
import { CONTAINER_TEMPLATE_MOBILE_CONFIG } from "./config/containerTemplate.mobile";
import { CONTAINER_TEMPLATE_TABLET_CONFIG } from "./config/containerTemplate.tablet";
import type { ContainerTemplateDeviceConfig } from "./config/types/containerTemplate.deviceConfig";
import type { GetContainerTemplateDeviceConfig } from "./types/containerTemplate.deviceConfig";

const CONTAINER_TEMPLATE_DEVICE_CONFIG: Record<BreakpointType, ContainerTemplateDeviceConfig> = {
  [BREAKPOINT_TYPE.MOBILE]: CONTAINER_TEMPLATE_MOBILE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: CONTAINER_TEMPLATE_TABLET_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: CONTAINER_TEMPLATE_DESKTOP_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: CONTAINER_TEMPLATE_DESKTOP_CONFIG,
};

export const getContainerTemplateDeviceConfig: GetContainerTemplateDeviceConfig = (breakpoint) => {
  return CONTAINER_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
