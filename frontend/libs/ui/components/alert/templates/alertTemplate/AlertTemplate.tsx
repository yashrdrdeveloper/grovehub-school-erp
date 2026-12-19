import type React from "react";

import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { ALERT_ROLE_BY_VARIANT } from "../../constants/alert.roleByVariant";
import { AlertSurface } from "../../components/alertSurface/AlertSurface";
import { cn } from "../../../../helpers/cn";

import { getAlertTemplateDeviceConfig } from "./helpers/deviceConfig/alertTemplate.deviceConfig";
import type { AlertTemplateProps } from "./types/alertTemplate.props";

export const AlertTemplate: React.FC<AlertTemplateProps> = (props) => {
  const { action, children, className, variant, ...rest } = props;

  const breakpoint = useBreakpoint();
  const deviceConfig = getAlertTemplateDeviceConfig(breakpoint);
  const role = ALERT_ROLE_BY_VARIANT[variant];

  return (
    <AlertSurface {...rest} action={action} className={cn(deviceConfig.className, className)} role={role} variant={variant}>
      {children}
    </AlertSurface>
  );
};
