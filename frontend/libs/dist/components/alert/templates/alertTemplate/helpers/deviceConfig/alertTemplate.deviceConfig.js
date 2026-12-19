import { BREAKPOINT_TYPE } from "../../../../../../hooks/useBreakpoint";
import { ALERT_TEMPLATE_DESKTOP_DEVICE_CONFIG } from "./config/alertTemplate.desktop";
import { ALERT_TEMPLATE_MOBILE_DEVICE_CONFIG } from "./config/alertTemplate.mobile";
import { ALERT_TEMPLATE_TABLET_DEVICE_CONFIG } from "./config/alertTemplate.tablet";
const ALERT_TEMPLATE_DEVICE_CONFIG = {
    [BREAKPOINT_TYPE.MOBILE]: ALERT_TEMPLATE_MOBILE_DEVICE_CONFIG,
    [BREAKPOINT_TYPE.TABLET]: ALERT_TEMPLATE_TABLET_DEVICE_CONFIG,
    [BREAKPOINT_TYPE.DESKTOP]: ALERT_TEMPLATE_DESKTOP_DEVICE_CONFIG,
    [BREAKPOINT_TYPE.LARGE]: ALERT_TEMPLATE_DESKTOP_DEVICE_CONFIG,
};
export const getAlertTemplateDeviceConfig = (breakpoint) => {
    return ALERT_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
