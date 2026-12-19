import type React from "react";
import { Tooltip as TooltipPrimitive, TooltipContent, TooltipProvider, TooltipTrigger } from "./components/tooltipBase/TooltipBase";
import type { TooltipProps } from "./types/tooltip.props";

export const Tooltip = (props: TooltipProps): React.JSX.Element => {
  const { children, content, delayDuration = 350 } = props;
  return <TooltipProvider delayDuration={delayDuration}><TooltipPrimitive><TooltipTrigger asChild>{children}</TooltipTrigger><TooltipContent>{content}</TooltipContent></TooltipPrimitive></TooltipProvider>;
};
