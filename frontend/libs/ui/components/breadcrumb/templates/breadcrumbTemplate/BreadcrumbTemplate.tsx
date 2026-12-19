import type React from "react";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { cn } from "../../../../helpers/cn";
import { BREADCRUMB_DATA_SLOT } from "../../constants/breadcrumb.dataSlots";
import { getBreadcrumbTemplateDeviceConfig } from "./helpers/deviceConfig/breadcrumbTemplate.deviceConfig";
import type { BreadcrumbTemplateProps } from "./types/breadcrumbTemplate.props";

export const BreadcrumbTemplate: React.FC<BreadcrumbTemplateProps> = (props) => {
  const { children, className, label, ...rest } = props;
  const breakpoint = useBreakpoint();
  const deviceConfig = getBreadcrumbTemplateDeviceConfig(breakpoint);

  return (
    <nav {...rest} aria-label={label} className={className} data-slot={BREADCRUMB_DATA_SLOT.ROOT}>
      <ol className={cn(deviceConfig.listClassName)} data-slot={BREADCRUMB_DATA_SLOT.LIST}>
        {children}
      </ol>
    </nav>
  );
};
