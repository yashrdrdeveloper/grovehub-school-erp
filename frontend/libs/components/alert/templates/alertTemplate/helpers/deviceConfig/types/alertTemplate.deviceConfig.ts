import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import type { AlertTemplateDeviceConfig } from "../config/types/alertTemplate.deviceConfig";

export type GetAlertTemplateDeviceConfig = (breakpoint: BreakpointType) => AlertTemplateDeviceConfig;
