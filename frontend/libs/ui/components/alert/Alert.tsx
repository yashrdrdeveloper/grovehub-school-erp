import type React from "react";
import { AlertContent } from "./components/alertContent/AlertContent";
import { ALERT_VARIANT } from "./constants/alert.variant";
import { AlertTemplate } from "./templates/alertTemplate/AlertTemplate";
import type { AlertProps } from "./types/alert.props";

export const Alert: React.FC<AlertProps> = (props) => {
  const { action, description, title, variant = ALERT_VARIANT.DEFAULT, ...rest } = props;

  return (
    <AlertTemplate {...rest} action={action} variant={variant}>
      <AlertContent description={description} title={title} />
    </AlertTemplate>
  );
};
