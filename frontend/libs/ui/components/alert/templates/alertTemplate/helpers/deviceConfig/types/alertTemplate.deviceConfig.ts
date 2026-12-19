import type { BreakpointType } from "../../../../../../../../hooks/constants/types/breakpoint.type";
import type { AlertTemplateDeviceConfig } from "../config/types/alertTemplate.deviceConfig";

export type GetAlertTemplateDeviceConfig = (breakpoint: BreakpointType) => AlertTemplateDeviceConfig;
