import type { BreakpointType } from "../../../../../../../../hooks/constants/types/breakpoint.type";
import type { ButtonTemplateDeviceConfig } from "../config/types/buttonTemplate.deviceConfig";

export type GetButtonTemplateDeviceConfig = (breakpoint: BreakpointType) => ButtonTemplateDeviceConfig;
