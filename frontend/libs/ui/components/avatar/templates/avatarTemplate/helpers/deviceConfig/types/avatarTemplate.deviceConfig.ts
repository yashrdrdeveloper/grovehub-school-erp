import type { BreakpointType } from "../../../../../../../../hooks/constants/types/breakpoint.type";
import type { AvatarTemplateDeviceConfig } from "../config/types/avatarTemplate.deviceConfig";

export type GetAvatarTemplateDeviceConfig = (breakpoint: BreakpointType) => AvatarTemplateDeviceConfig;
