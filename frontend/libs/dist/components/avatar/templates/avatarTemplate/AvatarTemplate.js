import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { cn } from "../../../../utils/cn";
import { AvatarRoot } from "../../components/avatarRoot/AvatarRoot";
import { getAvatarTemplateDeviceConfig } from "./helpers/deviceConfig/avatarTemplate.deviceConfig";
export const AvatarTemplate = (props) => {
    const { children, className, size } = props;
    const breakpoint = useBreakpoint();
    const deviceConfig = getAvatarTemplateDeviceConfig(breakpoint);
    const sizeClassName = deviceConfig.sizeClassNames[size];
    const resolvedClassName = cn(className, sizeClassName);
    return (_jsx(AvatarRoot, { className: resolvedClassName, size: size, children: children }));
};
