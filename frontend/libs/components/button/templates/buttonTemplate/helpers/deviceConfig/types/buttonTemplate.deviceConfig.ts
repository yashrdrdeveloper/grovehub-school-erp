import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import type { ButtonTemplateDeviceConfig } from "../config/types/buttonTemplate.deviceConfig";

export type GetButtonTemplateDeviceConfig = (
  breakpoint: BreakpointType,
) => ButtonTemplateDeviceConfig;
