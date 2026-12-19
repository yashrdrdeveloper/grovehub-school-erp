import type React from "react";
import type { ControlSize } from "../../types/controlSize";
import type { ButtonVariant } from "../constants/types/button.variant";
export interface ButtonProps extends Omit<React.ComponentProps<"button">, "size"> {
    size?: ControlSize;
    variant?: ButtonVariant;
    loading?: boolean;
    fullWidth?: boolean;
}
