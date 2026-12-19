import type React from "react";
import { INPUT_ADORNMENT_CLASSES } from "../../styles/input.classes";
import type { InputAdornmentProps } from "./types/inputAdornment.props";

export const InputAdornment: React.FC<InputAdornmentProps> = (props) => {
  const { children } = props;

  if (!children) {
    return null;
  }

  return <span className={INPUT_ADORNMENT_CLASSES}>{children}</span>;
};
