import type { ControlSize } from "../../../../constants/types/controlSize";
import type { ButtonProps } from "../../../types/button.props";
import type { ButtonVariant } from "../../../constants/types/button.variant";
export interface ButtonTemplateProps extends Omit<ButtonProps, "fullWidth" | "loading" | "size" | "variant"> {
    fullWidth: boolean;
    loading: boolean;
    size: ControlSize;
    variant: ButtonVariant;
}
