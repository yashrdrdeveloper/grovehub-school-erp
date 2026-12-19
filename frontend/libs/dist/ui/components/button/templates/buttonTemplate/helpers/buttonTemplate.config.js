import { BREAKPOINT_TYPE } from "../../../../../../hooks/constants/breakpoint.type";
import { BUTTON_TEMPLATE_DESKTOP_CONFIG } from "./config/buttonTemplate.desktop";
import { BUTTON_TEMPLATE_MOBILE_CONFIG } from "./config/buttonTemplate.mobile";
import { BUTTON_TEMPLATE_TABLET_CONFIG } from "./config/buttonTemplate.tablet";
const BUTTON_TEMPLATE_CONFIG = {
    [BREAKPOINT_TYPE.MOBILE]: BUTTON_TEMPLATE_MOBILE_CONFIG,
    [BREAKPOINT_TYPE.TABLET]: BUTTON_TEMPLATE_TABLET_CONFIG,
    [BREAKPOINT_TYPE.DESKTOP]: BUTTON_TEMPLATE_DESKTOP_CONFIG,
    [BREAKPOINT_TYPE.LARGE]: BUTTON_TEMPLATE_DESKTOP_CONFIG,
};
export const getButtonTemplateConfig = (breakpoint) => {
    return BUTTON_TEMPLATE_CONFIG[breakpoint];
};
