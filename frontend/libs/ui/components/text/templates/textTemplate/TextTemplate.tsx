import * as React from "react";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { getTextTemplateDeviceConfig } from "./helpers/deviceConfig/textTemplate.deviceConfig";
import { getTextTemplateTypeConfig } from "./helpers/typeConfig/textTemplate.typeConfig";
import type { TextTemplateProps } from "./types/textTemplate.props";

export const TextTemplate = (props: TextTemplateProps): React.JSX.Element => {
  const { as, children, className, size, ...rest } = props;
  const breakpoint = useBreakpoint();
  const deviceConfig = getTextTemplateDeviceConfig(breakpoint);
  const typeConfig = getTextTemplateTypeConfig(as, { className, deviceConfig, restProps: rest, size });
  const textElement = React.createElement(typeConfig.renderer, typeConfig.rendererProps, children);

  return textElement;
};
