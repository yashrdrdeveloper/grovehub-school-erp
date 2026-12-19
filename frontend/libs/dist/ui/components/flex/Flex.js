import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../helpers/cn";
import { FLEX_ALIGN_CLASSES, FLEX_DIRECTION_CLASSES, FLEX_GAP_CLASSES, FLEX_JUSTIFY_CLASSES, FLEX_WRAP_CLASSES } from "./styles/flex.classes";
export const Flex = (props) => {
    const { align = "stretch", children, className, direction = "row", gap = "none", justify = "start", wrap = false, ...rest } = props;
    const classes = ["flex", FLEX_DIRECTION_CLASSES[direction], FLEX_ALIGN_CLASSES[align], FLEX_JUSTIFY_CLASSES[justify], FLEX_GAP_CLASSES[gap], className];
    if (wrap)
        classes.push(FLEX_WRAP_CLASSES);
    return _jsx("div", { className: cn(...classes), ...rest, children: children });
};
