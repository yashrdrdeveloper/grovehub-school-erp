import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { cn } from "../../../../helpers/cn";
import { getContainerTemplateConfig } from "./helpers/containerTemplate.config";
export const ContainerTemplate = (props) => {
    const { children, className, width, ...rest } = props;
    const breakpoint = useBreakpoint();
    const config = getContainerTemplateConfig(breakpoint);
    const widthClassName = config.widthClassNames[width];
    const classes = cn(config.baseClassName, widthClassName, className);
    return (_jsx("div", { ...rest, className: classes, children: children }));
};
