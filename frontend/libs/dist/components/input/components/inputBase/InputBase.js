import { jsx as _jsx } from "react/jsx-runtime";
import { forwardRef } from "react";
import { cn } from "../../../../utils/cn";
import { INPUT_BASE_CLASSES } from "./styles/inputBase.classes";
export const InputBase = forwardRef((props, ref) => {
    const { className, type, ...rest } = props;
    return (_jsx("input", { ...rest, className: cn(INPUT_BASE_CLASSES, className), "data-slot": "input", ref: ref, type: type }));
});
InputBase.displayName = "InputBase";
