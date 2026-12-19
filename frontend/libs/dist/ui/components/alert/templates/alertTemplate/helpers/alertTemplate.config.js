import { BREAKPOINT_TYPE } from "../../../../../../hooks/constants/breakpoint.type";
import { ALERT_TEMPLATE_DESKTOP_CONFIG } from "./config/alertTemplate.desktop";
import { ALERT_TEMPLATE_MOBILE_CONFIG } from "./config/alertTemplate.mobile";
import { ALERT_TEMPLATE_TABLET_CONFIG } from "./config/alertTemplate.tablet";
const ALERT_TEMPLATE_CONFIG = {
    [BREAKPOINT_TYPE.MOBILE]: ALERT_TEMPLATE_MOBILE_CONFIG,
    [BREAKPOINT_TYPE.TABLET]: ALERT_TEMPLATE_TABLET_CONFIG,
    [BREAKPOINT_TYPE.DESKTOP]: ALERT_TEMPLATE_DESKTOP_CONFIG,
    [BREAKPOINT_TYPE.LARGE]: ALERT_TEMPLATE_DESKTOP_CONFIG,
};
export const getAlertTemplateConfig = (breakpoint) => {
    return ALERT_TEMPLATE_CONFIG[breakpoint];
};
