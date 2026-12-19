import { jsx as _jsx } from "react/jsx-runtime";
import { forwardRef } from "react";
import { InputTemplate } from "./templates/inputTemplate/InputTemplate";
export const Input = forwardRef((props, ref) => {
    return _jsx(InputTemplate, { ...props, ref: ref });
});
Input.displayName = "Input";
