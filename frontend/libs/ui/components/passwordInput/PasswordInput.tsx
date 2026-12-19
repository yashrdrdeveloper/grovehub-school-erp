import { Eye, EyeOff } from "lucide-react";
import { useState } from "react";
import type React from "react";
import { __ } from "../../../i18n/translate";
import { BUTTON_VARIANT } from "../button";
import { IconButton } from "../iconButton/IconButton";
import { Input } from "../input/Input";
import { CONTROL_SIZE } from "../types/controlSize";
import type { PasswordInputProps } from "./types/passwordInput.props";
import { PASSWORD_INPUT_CLASSES, PASSWORD_INPUT_WRAPPER_CLASSES, PASSWORD_VISIBILITY_BUTTON_CLASSES, PASSWORD_VISIBILITY_ICON_CLASSES } from "./styles/passwordInput.classes";

export const PasswordInput = (props: PasswordInputProps): React.JSX.Element => {
  const { size = CONTROL_SIZE.MD, ...rest } = props;
  const [isVisible, setIsVisible] = useState(false);
  let label = __("Show password");
  let inputType: "text" | "password" = "password";
  let visibilityIcon: React.ReactNode = <Eye aria-hidden="true" className={PASSWORD_VISIBILITY_ICON_CLASSES} />;
  if (isVisible) {
    label = __("Hide password");
    inputType = "text";
    visibilityIcon = <EyeOff aria-hidden="true" className={PASSWORD_VISIBILITY_ICON_CLASSES} />;
  }
  return <div className={PASSWORD_INPUT_WRAPPER_CLASSES}><Input autoComplete="current-password" className={PASSWORD_INPUT_CLASSES} size={size} type={inputType} {...rest} /><IconButton aria-pressed={isVisible} className={PASSWORD_VISIBILITY_BUTTON_CLASSES} label={label} onClick={() => setIsVisible((visible) => !visible)} size={CONTROL_SIZE.SM} variant={BUTTON_VARIANT.GHOST}>{visibilityIcon}</IconButton></div>;
};
