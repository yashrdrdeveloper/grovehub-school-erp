import type { BreakpointType } from "../../../../../../../../hooks/constants/types/breakpoint.type";
import type { CardTemplateDeviceConfig } from "../config/types/cardTemplate.deviceConfig";

export type GetCardTemplateDeviceConfig = (breakpoint: BreakpointType) => CardTemplateDeviceConfig;
