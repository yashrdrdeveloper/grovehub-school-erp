import type React from "react";
import { cn } from "../../../../helpers/cn";
import { AlertAction } from "../alertAction/AlertAction";
import { ALERT_DATA_SLOT } from "../../constants/alert.dataSlots";
import { ALERT_STYLES } from "../../styles/alert.styles";
import type { AlertSurfaceProps } from "./types/alertSurface.props";

export const AlertSurface: React.FC<AlertSurfaceProps> = (props) => {
  const { action, children, className, role, variant } = props;

  return (
    <div className={cn(ALERT_STYLES({ variant }), className)} data-slot={ALERT_DATA_SLOT} role={role}>
      {children}
      <AlertAction>{action}</AlertAction>
    </div>
  );
};
