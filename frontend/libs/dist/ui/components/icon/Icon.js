import { jsx as _jsx } from "react/jsx-runtime";
import { ICON_SIZE } from "./constants/icon.size";
export const Icon = (props) => {
    const { className, icon: IconComponent, label, size = "md" } = props;
    const iconProps = { "aria-label": label, className, size: ICON_SIZE[size], strokeWidth: 1.75 };
    if (label === undefined)
        iconProps["aria-hidden"] = true;
    return _jsx(IconComponent, { ...iconProps });
};
