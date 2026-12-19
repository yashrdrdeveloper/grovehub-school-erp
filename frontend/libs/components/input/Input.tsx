import { forwardRef } from "react";
import { InputTemplate } from "./templates/inputTemplate/InputTemplate";
import type { InputProps } from "./types/input.props";

export const Input = forwardRef<HTMLInputElement, InputProps>((props, ref) => {
  return <InputTemplate {...props} ref={ref} />;
});

Input.displayName = "Input";
