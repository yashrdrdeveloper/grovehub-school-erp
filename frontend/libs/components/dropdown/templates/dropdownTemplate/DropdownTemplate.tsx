import { createElement } from "react";
import type React from "react";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { getDropdownTemplateLayoutConfig } from "./helpers/dropdownTemplate.layoutConfig";
import type { DropdownTemplateProps } from "./types/dropdownTemplate.props";

export const DropdownTemplate = (props: DropdownTemplateProps): React.JSX.Element => {
  const breakpoint = useBreakpoint();
  const layoutConfig = getDropdownTemplateLayoutConfig(breakpoint, props);

  return createElement(layoutConfig.renderer, layoutConfig.rendererProps);
};
