import type React from "react";
import type { AlertVariant } from "../constants/types/alert.variant";
export interface AlertProps extends Omit<React.ComponentProps<"div">, "role" | "title"> {
    title?: React.ReactNode;
    description: React.ReactNode;
    action?: React.ReactNode;
    variant?: AlertVariant;
}
