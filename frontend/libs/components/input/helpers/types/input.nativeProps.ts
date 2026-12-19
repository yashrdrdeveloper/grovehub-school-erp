import type React from "react";
import type { InputProps } from "../../types/input.props";

export type InputNativeProps = Omit<
  React.ComponentProps<"input">,
  "defaultValue" | "size" | "type" | "value"
>;

export type GetInputNativeProps = (props: InputProps) => InputNativeProps;
