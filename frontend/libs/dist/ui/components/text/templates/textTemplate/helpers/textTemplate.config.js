import { BREAKPOINT_TYPE } from "../../../../../../hooks/constants/breakpoint.type";
import { TEXT_TEMPLATE_DESKTOP_CONFIG } from "./config/textTemplate.desktop";
import { TEXT_TEMPLATE_MOBILE_CONFIG } from "./config/textTemplate.mobile";
import { TEXT_TEMPLATE_TABLET_CONFIG } from "./config/textTemplate.tablet";
const TEXT_TEMPLATE_CONFIG = {
    [BREAKPOINT_TYPE.MOBILE]: TEXT_TEMPLATE_MOBILE_CONFIG,
    [BREAKPOINT_TYPE.TABLET]: TEXT_TEMPLATE_TABLET_CONFIG,
    [BREAKPOINT_TYPE.DESKTOP]: TEXT_TEMPLATE_DESKTOP_CONFIG,
    [BREAKPOINT_TYPE.LARGE]: TEXT_TEMPLATE_DESKTOP_CONFIG,
};
export const getTextTemplateConfig = (breakpoint) => {
    return TEXT_TEMPLATE_CONFIG[breakpoint];
};
