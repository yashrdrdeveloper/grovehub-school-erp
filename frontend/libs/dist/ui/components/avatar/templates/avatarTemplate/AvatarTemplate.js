import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { cn } from "../../../../helpers/cn";
import { AvatarRoot } from "../../components/avatarRoot/AvatarRoot";
import { AVATAR_TEMPLATE_SIZE_CLASSES } from "./helpers/avatarTemplate.config";
export const AvatarTemplate = (props) => {
    const { children, className, size } = props;
    const breakpoint = useBreakpoint();
    const breakpointSizeClasses = AVATAR_TEMPLATE_SIZE_CLASSES[breakpoint];
    const sizeClassName = breakpointSizeClasses[size];
    const resolvedClassName = cn(sizeClassName, className);
    return (_jsx(AvatarRoot, { className: resolvedClassName, size: size, children: children }));
};
