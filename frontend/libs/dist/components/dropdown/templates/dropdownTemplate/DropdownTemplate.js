import { createElement } from "react";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { getDropdownTemplateLayoutConfig } from "./helpers/dropdownTemplate.layoutConfig";
export const DropdownTemplate = (props) => {
    const breakpoint = useBreakpoint();
    const layoutConfig = getDropdownTemplateLayoutConfig(breakpoint, props);
    return createElement(layoutConfig.renderer, layoutConfig.rendererProps);
};
