import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import * as CheckboxPrimitive from "@radix-ui/react-checkbox";
import { Check } from "lucide-react";
import { cn } from "../../utils/cn";
import { CHECKBOX_VARIANT } from "./constants/checkbox.variant";
import { CHECKBOX_ITEM_BOX_CLASSES, CHECKBOX_INDICATOR_CLASS_BY_VARIANT, CHECKBOX_STYLES, } from "./styles/checkbox.styles";
export const Checkbox = (props) => {
    const { children, className, variant = CHECKBOX_VARIANT.DEFAULT, ...rest } = props;
    const itemBox = variant === CHECKBOX_VARIANT.ITEM && (_jsx("span", { "aria-hidden": "true", className: CHECKBOX_ITEM_BOX_CLASSES }));
    return (_jsxs(CheckboxPrimitive.Root, { className: cn(CHECKBOX_STYLES({ variant }), className), ...rest, children: [itemBox, children, _jsx(CheckboxPrimitive.Indicator, { className: CHECKBOX_INDICATOR_CLASS_BY_VARIANT[variant], "data-slot": "checkbox-indicator", children: _jsx(Check, { "aria-hidden": "true", className: "size-3", strokeWidth: 3 }) })] }));
};
