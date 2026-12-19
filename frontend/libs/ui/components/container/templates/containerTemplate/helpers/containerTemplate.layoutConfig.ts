import type { BreakpointType } from "../../../../../../hooks/constants/types/breakpoint.type";
import { getContainerTemplateDeviceConfig } from "./deviceConfig/containerTemplate.deviceConfig";
import { getContainerTemplateTypeConfig } from "./typeConfig/containerTemplate.typeConfig";
import type { ContainerTemplateTypeConfig } from "./typeConfig/types/containerTemplate.typeConfig";
import type { ContainerTemplateProps } from "../types/containerTemplate.props";

export const getContainerTemplateLayoutConfig = (
  props: ContainerTemplateProps,
  breakpoint: BreakpointType,
): ContainerTemplateTypeConfig => {
  const deviceConfig = getContainerTemplateDeviceConfig(breakpoint);
  const baseClassNames = [deviceConfig.baseClassName, deviceConfig.widthClassNames[props.width]];
  const typeConfig = getContainerTemplateTypeConfig(props, baseClassNames);

  return typeConfig;
};
