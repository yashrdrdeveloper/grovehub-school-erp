import type React from "react";
import { Button } from "../button/Button";
import { CONTROL_SIZE } from "../types/controlSize";
import type { IconButtonProps } from "./types/iconButton.props";
import { ICON_BUTTON_CLASSES } from "./styles/iconButton.classes";

export const IconButton = (props: IconButtonProps): React.JSX.Element => {
  const { children, label, size = CONTROL_SIZE.MD, type = "button", ...rest } = props;
  return <Button aria-label={label} className={ICON_BUTTON_CLASSES} size={size} type={type} {...rest}>{children}</Button>;
};
