import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import type { DialogTemplateDeviceConfig } from "../config/types/dialogTemplate.deviceConfig";

export type GetDialogTemplateDeviceConfig = (breakpoint: BreakpointType) => DialogTemplateDeviceConfig;
