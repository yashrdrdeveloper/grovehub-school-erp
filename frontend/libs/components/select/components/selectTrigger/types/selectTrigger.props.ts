import type React from "react";

export interface SelectTriggerProps extends Omit<
  React.ComponentProps<"button">,
  | "aria-expanded"
  | "aria-haspopup"
  | "aria-label"
  | "className"
  | "disabled"
  | "id"
  | "placeholder"
  | "required"
  | "size"
  | "type"
  | "value"
> {
  label: string;
  placeholder: string;
  value: string;
  expanded: boolean;
  id?: string | undefined;
  required?: boolean;
  className?: string | undefined;
  "aria-describedby"?: string | undefined;
  "aria-invalid"?:
    boolean | "true" | "false" | "grammar" | "spelling" | undefined;
  disabled?: boolean;
  invalid?: boolean;
}
