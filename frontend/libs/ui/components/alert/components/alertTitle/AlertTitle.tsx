import type React from "react";
import { cn } from "../../../../helpers/cn";
import { ALERT_TITLE_DATA_SLOT } from "./constants/alertTitle.dataSlot";
import { ALERT_TITLE_CLASSES } from "./styles/alertTitle.classes";
import type { AlertTitleProps } from "./types/alertTitle.props";

export const AlertTitle: React.FC<AlertTitleProps> = (props) => {
  const { children, className, ...rest } = props;
  return <div className={cn(ALERT_TITLE_CLASSES, className)} data-slot={ALERT_TITLE_DATA_SLOT} {...rest}>{children}</div>;
};
