import { BREAKPOINT_TYPE } from "../../../../../../hooks/constants/breakpoint.type";
import { BREADCRUMB_TEMPLATE_DESKTOP_CONFIG } from "./config/breadcrumbTemplate.desktop";
import { BREADCRUMB_TEMPLATE_MOBILE_CONFIG } from "./config/breadcrumbTemplate.mobile";
import { BREADCRUMB_TEMPLATE_TABLET_CONFIG } from "./config/breadcrumbTemplate.tablet";
const BREADCRUMB_TEMPLATE_CONFIG = {
    [BREAKPOINT_TYPE.MOBILE]: BREADCRUMB_TEMPLATE_MOBILE_CONFIG,
    [BREAKPOINT_TYPE.TABLET]: BREADCRUMB_TEMPLATE_TABLET_CONFIG,
    [BREAKPOINT_TYPE.DESKTOP]: BREADCRUMB_TEMPLATE_DESKTOP_CONFIG,
    [BREAKPOINT_TYPE.LARGE]: BREADCRUMB_TEMPLATE_DESKTOP_CONFIG,
};
export const getBreadcrumbTemplateConfig = (breakpoint) => {
    return BREADCRUMB_TEMPLATE_CONFIG[breakpoint];
};
