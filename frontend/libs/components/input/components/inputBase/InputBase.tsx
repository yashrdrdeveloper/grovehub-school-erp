import { forwardRef } from "react";
import type React from "react";
import { cn } from "../../../../utils/cn";
import { INPUT_BASE_CLASSES } from "./styles/inputBase.classes";

export const InputBase = forwardRef<
  HTMLInputElement,
  React.ComponentProps<"input">
>((props, ref) => {
  const { className, type, ...rest } = props;

  return (
    <input
      {...rest}
      className={cn(INPUT_BASE_CLASSES, className)}
      data-slot="input"
      ref={ref}
      type={type}
    />
  );
});

InputBase.displayName = "InputBase";
