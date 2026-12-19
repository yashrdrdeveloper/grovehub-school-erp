import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { ALERT_ROLE_BY_VARIANT } from "../../constants/alert.roleByVariant";
import { AlertSurface } from "../../components/alertSurface/AlertSurface";
import { cn } from "../../../../helpers/cn";
import { getAlertTemplateConfig } from "./helpers/alertTemplate.config";
export const AlertTemplate = (props) => {
    const { action, children, className, variant, ...rest } = props;
    const breakpoint = useBreakpoint();
    const config = getAlertTemplateConfig(breakpoint);
    const role = ALERT_ROLE_BY_VARIANT[variant];
    return (_jsx(AlertSurface, { ...rest, action: action, className: cn(config.className, className), role: role, variant: variant, children: children }));
};
