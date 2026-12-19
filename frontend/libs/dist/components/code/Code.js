import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../utils/cn";
import { CODE_BASE_CLASSES } from "./styles/code.classes";
export const Code = (props) => {
    const { children, className, ...rest } = props;
    return (_jsx("pre", { className: cn(CODE_BASE_CLASSES, className), ...rest, children: _jsx("code", { children: children }) }));
};
