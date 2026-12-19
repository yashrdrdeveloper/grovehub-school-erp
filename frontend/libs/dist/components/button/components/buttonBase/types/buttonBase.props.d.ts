import type React from "react";
import type { ButtonBaseSize } from "../../../constants/types/button.baseSize";
import type { ButtonBaseVariant } from "../../../constants/types/button.baseVariant";
export type ButtonBaseProps = Omit<React.ComponentProps<"button">, "size"> & {
    asChild?: boolean;
    size?: ButtonBaseSize;
    variant?: ButtonBaseVariant;
};
