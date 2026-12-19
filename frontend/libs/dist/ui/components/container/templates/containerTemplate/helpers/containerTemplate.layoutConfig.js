import { getContainerTemplateDeviceConfig } from "./deviceConfig/containerTemplate.deviceConfig";
import { getContainerTemplateTypeConfig } from "./typeConfig/containerTemplate.typeConfig";
export const getContainerTemplateLayoutConfig = (props, breakpoint) => {
    const deviceConfig = getContainerTemplateDeviceConfig(breakpoint);
    const baseClassNames = [deviceConfig.baseClassName, deviceConfig.widthClassNames[props.width]];
    const typeConfig = getContainerTemplateTypeConfig(props, baseClassNames);
    return typeConfig;
};
