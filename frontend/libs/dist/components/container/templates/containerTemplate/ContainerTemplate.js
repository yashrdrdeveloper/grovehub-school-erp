import { createElement } from "react";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { getContainerTemplateLayoutConfig } from "./helpers/containerTemplate.layoutConfig";
export const ContainerTemplate = (props) => {
    const { children } = props;
    const breakpoint = useBreakpoint();
    const layoutConfig = getContainerTemplateLayoutConfig(props, breakpoint);
    return createElement(layoutConfig.renderer, layoutConfig.rendererProps, children);
};
