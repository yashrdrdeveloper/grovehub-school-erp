import { cn } from "../../../../../../../utils/cn";
import { ICON_FILL } from "../../../../../constants/icon.fill";
import { ICON_STROKE_WIDTH } from "../../../../../constants/icon.strokeWidth";
import { getIconAccessibilityProps } from "../../icon.accessibility";
export const getIconFilledConfig = (input) => {
    const { className, deviceConfig, icon, label, restProps, size } = input;
    const iconSize = deviceConfig.sizeByIconSize[size];
    const iconClassName = cn(className);
    const accessibilityProps = getIconAccessibilityProps(label);
    const rendererProps = {
        ...restProps,
        ...accessibilityProps,
        className: iconClassName,
        fill: ICON_FILL.CURRENT_COLOR,
        size: iconSize,
        strokeWidth: ICON_STROKE_WIDTH,
    };
    return { renderer: icon, rendererProps };
};
