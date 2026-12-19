import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { cn } from "../../../../helpers/cn";
import { BREADCRUMB_DATA_SLOT } from "../../constants/breadcrumb.dataSlots";
import { getBreadcrumbTemplateConfig } from "./helpers/breadcrumbTemplate.config";
export const BreadcrumbTemplate = (props) => {
    const { children, className, label, ...rest } = props;
    const breakpoint = useBreakpoint();
    const config = getBreadcrumbTemplateConfig(breakpoint);
    return (_jsx("nav", { ...rest, "aria-label": label, className: className, "data-slot": BREADCRUMB_DATA_SLOT.ROOT, children: _jsx("ol", { className: cn(config.listClassName), "data-slot": BREADCRUMB_DATA_SLOT.LIST, children: children }) }));
};
