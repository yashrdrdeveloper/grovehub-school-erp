import type React from "react";
import { CONTROL_SIZE } from "../constants/controlSize";
import { BUTTON_VARIANT } from "./constants/button.variant";
import { ButtonTemplate } from "./templates/buttonTemplate/ButtonTemplate";
import type { ButtonProps } from "./types/button.props";

export const Button = (props: ButtonProps): React.JSX.Element => {
  const {
    children,
    fullWidth = false,
    loading = false,
    size = CONTROL_SIZE.MD,
    variant = BUTTON_VARIANT.PRIMARY,
    ...rest
  } = props;

  return (
    <ButtonTemplate
      fullWidth={fullWidth}
      loading={loading}
      size={size}
      variant={variant}
      {...rest}
    >
      {children}
    </ButtonTemplate>
  );
};
