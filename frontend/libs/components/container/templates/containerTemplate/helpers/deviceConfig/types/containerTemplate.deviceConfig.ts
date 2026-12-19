import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import type { ContainerTemplateDeviceConfig } from "../config/types/containerTemplate.deviceConfig";

export type GetContainerTemplateDeviceConfig = (breakpoint: BreakpointType) => ContainerTemplateDeviceConfig;
