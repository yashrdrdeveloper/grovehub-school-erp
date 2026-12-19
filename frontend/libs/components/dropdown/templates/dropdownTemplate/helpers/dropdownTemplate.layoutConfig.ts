import type { BreakpointType } from "../../../../../hooks/useBreakpoint";
import { getDropdownTemplateDeviceConfig } from "./deviceConfig/dropdownTemplate.deviceConfig";
import { getDropdownTemplateTypeConfig } from "./typeConfig/dropdownTemplate.typeConfig";
import type { DropdownTemplateProps } from "../types/dropdownTemplate.props";
import type { GetDropdownTemplateLayoutConfig } from "./types/dropdownTemplate.layoutConfig";

export const getDropdownTemplateLayoutConfig: GetDropdownTemplateLayoutConfig = (breakpoint: BreakpointType, props: DropdownTemplateProps) => {
  const deviceConfig = getDropdownTemplateDeviceConfig(breakpoint);
  const typeConfig = getDropdownTemplateTypeConfig(deviceConfig.presentation, props);

  return typeConfig;
};
