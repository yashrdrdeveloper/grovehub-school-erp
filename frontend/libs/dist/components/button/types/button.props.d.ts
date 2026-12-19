import type React from "react";
import type { ControlSize } from "../../constants/types/controlSize";
import type { ButtonVariant } from "../constants/types/button.variant";
export interface ButtonProps extends Omit<React.ComponentProps<"button">, "prefix" | "size" | "suffix"> {
    size?: ControlSize;
    variant?: ButtonVariant;
    loading?: boolean;
    fullWidth?: boolean;
    prefix?: React.ReactNode;
    suffix?: React.ReactNode;
    iconOnly?: boolean;
    showIconOnMobileAndTablet?: boolean;
}
