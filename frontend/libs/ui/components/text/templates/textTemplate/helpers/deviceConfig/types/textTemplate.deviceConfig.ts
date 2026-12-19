import type { BreakpointType } from "../../../../../../../../hooks/constants/types/breakpoint.type";
import type { TextTemplateDeviceConfig } from "../config/types/textTemplate.deviceConfig";

export type GetTextTemplateDeviceConfig = (breakpoint: BreakpointType) => TextTemplateDeviceConfig;
