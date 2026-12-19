import type React from "react";
import { ALERT_ACTION_DATA_SLOT } from "./constants/alertAction.dataSlot";
import { ALERT_ACTION_CLASSES } from "./styles/alertAction.classes";
import type { AlertActionProps } from "./types/alertAction.props";

export const AlertAction: React.FC<AlertActionProps> = (props) => {
  const { children } = props;
  if (children === undefined || children === null || children === false) return null;
  return <div className={ALERT_ACTION_CLASSES} data-slot={ALERT_ACTION_DATA_SLOT}>{children}</div>;
};
