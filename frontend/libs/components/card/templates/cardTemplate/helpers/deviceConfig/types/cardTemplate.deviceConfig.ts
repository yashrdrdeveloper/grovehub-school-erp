import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import type { CardTemplateDeviceConfig } from "../config/types/cardTemplate.deviceConfig";

export type GetCardTemplateDeviceConfig = (breakpoint: BreakpointType) => CardTemplateDeviceConfig;
