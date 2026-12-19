import type React from "react";
import { cn } from "../../../../helpers/cn";
import { ALERT_DESCRIPTION_DATA_SLOT } from "./constants/alertDescription.dataSlot";
import { ALERT_DESCRIPTION_CLASSES } from "./styles/alertDescription.classes";
import type { AlertDescriptionProps } from "./types/alertDescription.props";

export const AlertDescription: React.FC<AlertDescriptionProps> = (props) => {
  const { children, className, ...rest } = props;
  return <div className={cn(ALERT_DESCRIPTION_CLASSES, className)} data-slot={ALERT_DESCRIPTION_DATA_SLOT} {...rest}>{children}</div>;
};
