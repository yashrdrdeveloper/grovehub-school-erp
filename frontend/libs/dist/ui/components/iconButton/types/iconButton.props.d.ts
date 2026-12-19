import type React from "react";
import type { ButtonProps } from "../../button/types/button.props";
export interface IconButtonProps extends Omit<ButtonProps, "children" | "variant"> {
    children: React.ReactNode;
    label: string;
    variant?: NonNullable<ButtonProps["variant"]>;
}
