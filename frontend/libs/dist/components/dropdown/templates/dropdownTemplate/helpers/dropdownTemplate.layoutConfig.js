import { getDropdownTemplateDeviceConfig } from "./deviceConfig/dropdownTemplate.deviceConfig";
import { getDropdownTemplateTypeConfig } from "./typeConfig/dropdownTemplate.typeConfig";
export const getDropdownTemplateLayoutConfig = (breakpoint, props) => {
    const deviceConfig = getDropdownTemplateDeviceConfig(breakpoint);
    const typeConfig = getDropdownTemplateTypeConfig(deviceConfig.presentation, props);
    return typeConfig;
};
