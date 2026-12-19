import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import type { IconTemplateDeviceConfig } from "../config/types/iconTemplate.deviceConfig";

export type GetIconTemplateDeviceConfig = (breakpoint: BreakpointType) => IconTemplateDeviceConfig;
