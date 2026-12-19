import { BREAKPOINT_TYPE } from "../../../../../../../hooks/constants/breakpoint.type";
import type { BreakpointType } from "../../../../../../../hooks/constants/types/breakpoint.type";
import { AVATAR_TEMPLATE_DESKTOP_DEVICE_CONFIG } from "./config/avatarTemplate.desktop";
import { AVATAR_TEMPLATE_MOBILE_DEVICE_CONFIG } from "./config/avatarTemplate.mobile";
import { AVATAR_TEMPLATE_TABLET_DEVICE_CONFIG } from "./config/avatarTemplate.tablet";
import type { AvatarTemplateDeviceConfig } from "./config/types/avatarTemplate.deviceConfig";
import type { GetAvatarTemplateDeviceConfig } from "./types/avatarTemplate.deviceConfig";

const AVATAR_TEMPLATE_DEVICE_CONFIG: Record<BreakpointType, AvatarTemplateDeviceConfig> = {
  [BREAKPOINT_TYPE.MOBILE]: AVATAR_TEMPLATE_MOBILE_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.TABLET]: AVATAR_TEMPLATE_TABLET_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.DESKTOP]: AVATAR_TEMPLATE_DESKTOP_DEVICE_CONFIG,
  [BREAKPOINT_TYPE.LARGE]: AVATAR_TEMPLATE_DESKTOP_DEVICE_CONFIG,
};

export const getAvatarTemplateDeviceConfig: GetAvatarTemplateDeviceConfig = (breakpoint) => {
  return AVATAR_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
