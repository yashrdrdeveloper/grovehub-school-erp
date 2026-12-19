import { getDialogTemplateDeviceConfig } from "./deviceConfig/dialogTemplate.deviceConfig";
import { getDialogTemplateTypeConfig } from "./typeConfig/dialogTemplate.typeConfig";
export const getDialogTemplateLayoutConfig = (breakpoint, type, side) => {
    const deviceConfig = getDialogTemplateDeviceConfig(breakpoint);
    const typeConfig = getDialogTemplateTypeConfig(type, deviceConfig, side);
    return typeConfig;
};
