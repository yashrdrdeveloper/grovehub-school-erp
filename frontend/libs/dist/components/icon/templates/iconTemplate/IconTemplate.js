import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { ICON_SIZE } from "../../constants/icon.size";
import { ICON_TYPE } from "../../constants/icon.type";
import { getIconTemplateDeviceConfig } from "./helpers/deviceConfig/iconTemplate.deviceConfig";
import { getIconTemplateTypeConfig } from "./helpers/typeConfig/iconTemplate.typeConfig";
export const IconTemplate = (props) => {
    const { className, icon, iconType = ICON_TYPE.OUTLINE, label, size = ICON_SIZE.MEDIUM, ...restProps } = props;
    const breakpoint = useBreakpoint();
    const deviceConfig = getIconTemplateDeviceConfig(breakpoint);
    const typeConfig = getIconTemplateTypeConfig({ className, deviceConfig, icon, iconType, label, restProps, size });
    const IconRenderer = typeConfig.renderer;
    return _jsx(IconRenderer, { ...typeConfig.rendererProps });
};
