import { createElement } from "react";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { getContainerTemplateLayoutConfig } from "./helpers/containerTemplate.layoutConfig";
import type { ContainerTemplateProps } from "./types/containerTemplate.props";

export const ContainerTemplate = (props: ContainerTemplateProps): React.JSX.Element => {
  const { children } = props;
  const breakpoint = useBreakpoint();
  const layoutConfig = getContainerTemplateLayoutConfig(props, breakpoint);

  return createElement(layoutConfig.renderer, layoutConfig.rendererProps, children);
};
