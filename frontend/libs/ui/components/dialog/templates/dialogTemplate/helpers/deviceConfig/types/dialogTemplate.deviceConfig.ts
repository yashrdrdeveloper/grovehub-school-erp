import type { BreakpointType } from "../../../../../../../../hooks/constants/types/breakpoint.type";
import type { DialogTemplateDeviceConfig } from "../config/types/dialogTemplate.deviceConfig";

export type GetDialogTemplateDeviceConfig = (breakpoint: BreakpointType) => DialogTemplateDeviceConfig;
