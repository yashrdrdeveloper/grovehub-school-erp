import { BREAKPOINT_TYPE } from "../../../../../../hooks/useBreakpoint";
import { DROPDOWN_TEMPLATE_DESKTOP_DEVICE_CONFIG } from "./config/dropdownTemplate.desktop";
import { DROPDOWN_TEMPLATE_MOBILE_DEVICE_CONFIG } from "./config/dropdownTemplate.mobile";
import { DROPDOWN_TEMPLATE_TABLET_DEVICE_CONFIG } from "./config/dropdownTemplate.tablet";
const DROPDOWN_TEMPLATE_DEVICE_CONFIG = {
    [BREAKPOINT_TYPE.MOBILE]: DROPDOWN_TEMPLATE_MOBILE_DEVICE_CONFIG,
    [BREAKPOINT_TYPE.TABLET]: DROPDOWN_TEMPLATE_TABLET_DEVICE_CONFIG,
    [BREAKPOINT_TYPE.DESKTOP]: DROPDOWN_TEMPLATE_DESKTOP_DEVICE_CONFIG,
    [BREAKPOINT_TYPE.LARGE]: DROPDOWN_TEMPLATE_DESKTOP_DEVICE_CONFIG,
};
export const getDropdownTemplateDeviceConfig = (breakpoint) => {
    return DROPDOWN_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
