import type React from "react";
import type { AlertVariant } from "../../../constants/types/alert.variant";
export interface AlertTemplateProps extends Omit<React.ComponentProps<"div">, "role"> {
    children: React.ReactNode;
    action?: React.ReactNode;
    variant: AlertVariant;
}
