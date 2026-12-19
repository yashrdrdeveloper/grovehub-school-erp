import type { BreakpointType } from "../../../../../../../hooks/constants/types/breakpoint.type";
import type { AlertTemplateConfig } from "../config/types/alertTemplate.config";
export type GetAlertTemplateConfig = (breakpoint: BreakpointType) => AlertTemplateConfig;
