import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import * as React from "react";
import { cn } from "../../../../helpers/cn";
import * as TooltipPrimitive from "@radix-ui/react-tooltip";
import { TOOLTIP_ARROW_CLASSES, TOOLTIP_CONTENT_CLASSES } from "./styles/tooltipBase.classes";
function TooltipProvider({ delayDuration = 0, ...props }) {
    return (_jsx(TooltipPrimitive.Provider, { "data-slot": "tooltip-provider", delayDuration: delayDuration, ...props }));
}
function Tooltip({ ...props }) {
    return _jsx(TooltipPrimitive.Root, { "data-slot": "tooltip", ...props });
}
function TooltipTrigger({ ...props }) {
    return _jsx(TooltipPrimitive.Trigger, { "data-slot": "tooltip-trigger", ...props });
}
function TooltipContent({ className, sideOffset = 0, children, ...props }) {
    return (_jsx(TooltipPrimitive.Portal, { children: _jsxs(TooltipPrimitive.Content, { "data-slot": "tooltip-content", sideOffset: sideOffset, className: cn(TOOLTIP_CONTENT_CLASSES, className), ...props, children: [children, _jsx(TooltipPrimitive.Arrow, { className: TOOLTIP_ARROW_CLASSES })] }) }));
}
export { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger };
