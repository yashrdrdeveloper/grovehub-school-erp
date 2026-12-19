import type { BreakpointType } from "../../../../../../../hooks/useBreakpoint";
import type { DropdownTemplateDeviceConfig } from "../config/types/dropdownTemplate.deviceConfig";

export type GetDropdownTemplateDeviceConfig = (breakpoint: BreakpointType) => DropdownTemplateDeviceConfig;
