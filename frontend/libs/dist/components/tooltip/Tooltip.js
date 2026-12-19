import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { Tooltip as TooltipPrimitive, TooltipContent, TooltipProvider, TooltipTrigger } from "./components/tooltipBase/TooltipBase";
export const Tooltip = (props) => {
    const { children, content, delayDuration = 350 } = props;
    return _jsx(TooltipProvider, { delayDuration: delayDuration, children: _jsxs(TooltipPrimitive, { children: [_jsx(TooltipTrigger, { asChild: true, children: children }), _jsx(TooltipContent, { children: content })] }) });
};
