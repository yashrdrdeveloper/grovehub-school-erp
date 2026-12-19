import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import type { TextTemplateDeviceConfig } from "../config/types/textTemplate.deviceConfig";

export type GetTextTemplateDeviceConfig = (breakpoint: BreakpointType) => TextTemplateDeviceConfig;
