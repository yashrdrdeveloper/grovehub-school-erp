import type { BreakpointType } from "../../../../../../../../hooks/constants/types/breakpoint.type";
import type { ContainerTemplateDeviceConfig } from "../config/types/containerTemplate.deviceConfig";

export type GetContainerTemplateDeviceConfig = (breakpoint: BreakpointType) => ContainerTemplateDeviceConfig;
