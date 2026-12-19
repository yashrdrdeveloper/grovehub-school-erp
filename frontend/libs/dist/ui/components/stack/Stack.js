import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../helpers/cn";
import { STACK_ALIGN_CLASSES, STACK_BASE_CLASSES, STACK_GAP_CLASSES } from "./styles/stack.classes";
export const Stack = (props) => {
    const { align = "stretch", children, className, gap = "md", ...rest } = props;
    return _jsx("div", { className: cn(STACK_BASE_CLASSES, STACK_GAP_CLASSES[gap], STACK_ALIGN_CLASSES[align], className), ...rest, children: children });
};
