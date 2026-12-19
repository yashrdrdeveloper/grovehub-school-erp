import type { BreakpointType } from "../../../../../../../../hooks/constants/types/breakpoint.type";
import type { BreadcrumbTemplateDeviceConfig } from "../config/types/breadcrumbTemplate.deviceConfig";

export type GetBreadcrumbTemplateDeviceConfig = (breakpoint: BreakpointType) => BreadcrumbTemplateDeviceConfig;
