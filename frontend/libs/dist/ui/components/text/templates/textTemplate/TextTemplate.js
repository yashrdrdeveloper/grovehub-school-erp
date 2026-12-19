import * as React from "react";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { cn } from "../../../../helpers/cn";
import { getTextComponent } from "../../helpers/text.components";
import { getTextTemplateConfig } from "./helpers/textTemplate.config";
export const TextTemplate = (props) => {
    const { as, children, className, size, ...rest } = props;
    const breakpoint = useBreakpoint();
    const config = getTextTemplateConfig(breakpoint);
    const sizeClassName = config.sizeClassNames[size];
    const resolvedClassName = cn(sizeClassName, className);
    const Comp = getTextComponent(as);
    const componentProps = { className: resolvedClassName, ...rest };
    const textElement = React.createElement(Comp, componentProps, children);
    return textElement;
};
