import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import type { AvatarTemplateDeviceConfig } from "../config/types/avatarTemplate.deviceConfig";

export type GetAvatarTemplateDeviceConfig = (breakpoint: BreakpointType) => AvatarTemplateDeviceConfig;
