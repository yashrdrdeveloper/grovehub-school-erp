import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import type { BreadcrumbTemplateDeviceConfig } from "../config/types/breadcrumbTemplate.deviceConfig";

export type GetBreadcrumbTemplateDeviceConfig = (breakpoint: BreakpointType) => BreadcrumbTemplateDeviceConfig;
