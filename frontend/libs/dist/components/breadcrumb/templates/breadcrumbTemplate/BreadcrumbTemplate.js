import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { cn } from "../../../../utils/cn";
import { BREADCRUMB_DATA_SLOT } from "../../constants/breadcrumb.dataSlots";
import { getBreadcrumbTemplateDeviceConfig } from "./helpers/deviceConfig/breadcrumbTemplate.deviceConfig";
export const BreadcrumbTemplate = (props) => {
    const { children, className, label, ...rest } = props;
    const breakpoint = useBreakpoint();
    const deviceConfig = getBreadcrumbTemplateDeviceConfig(breakpoint);
    return (_jsx("nav", { ...rest, "aria-label": label, className: className, "data-slot": BREADCRUMB_DATA_SLOT.ROOT, children: _jsx("ol", { className: cn(deviceConfig.listClassName), "data-slot": BREADCRUMB_DATA_SLOT.LIST, children: children }) }));
};
