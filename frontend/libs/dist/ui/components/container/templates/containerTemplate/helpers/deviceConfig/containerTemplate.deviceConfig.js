import { BREAKPOINT_TYPE } from "../../../../../../../hooks/constants/breakpoint.type";
import { CONTAINER_TEMPLATE_DESKTOP_CONFIG } from "./config/containerTemplate.desktop";
import { CONTAINER_TEMPLATE_MOBILE_CONFIG } from "./config/containerTemplate.mobile";
import { CONTAINER_TEMPLATE_TABLET_CONFIG } from "./config/containerTemplate.tablet";
const CONTAINER_TEMPLATE_DEVICE_CONFIG = {
    [BREAKPOINT_TYPE.MOBILE]: CONTAINER_TEMPLATE_MOBILE_CONFIG,
    [BREAKPOINT_TYPE.TABLET]: CONTAINER_TEMPLATE_TABLET_CONFIG,
    [BREAKPOINT_TYPE.DESKTOP]: CONTAINER_TEMPLATE_DESKTOP_CONFIG,
    [BREAKPOINT_TYPE.LARGE]: CONTAINER_TEMPLATE_DESKTOP_CONFIG,
};
export const getContainerTemplateDeviceConfig = (breakpoint) => {
    return CONTAINER_TEMPLATE_DEVICE_CONFIG[breakpoint];
};
