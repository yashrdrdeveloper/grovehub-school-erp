import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { ALERT_ROLE_BY_VARIANT } from "../../constants/alert.roleByVariant";
import { AlertSurface } from "../../components/alertSurface/AlertSurface";
import { cn } from "../../../../utils/cn";
import { getAlertTemplateDeviceConfig } from "./helpers/deviceConfig/alertTemplate.deviceConfig";
export const AlertTemplate = (props) => {
    const { action, children, className, variant, ...rest } = props;
    const breakpoint = useBreakpoint();
    const deviceConfig = getAlertTemplateDeviceConfig(breakpoint);
    const role = ALERT_ROLE_BY_VARIANT[variant];
    return (_jsx(AlertSurface, { ...rest, action: action, className: cn(deviceConfig.className, className), role: role, variant: variant, children: children }));
};
