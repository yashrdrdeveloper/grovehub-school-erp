import type React from "react";
import * as CheckboxPrimitive from "@radix-ui/react-checkbox";
import { Check } from "lucide-react";
import { cn } from "../../utils/cn";
import { CHECKBOX_VARIANT } from "./constants/checkbox.variant";
import {
  CHECKBOX_ITEM_BOX_CLASSES,
  CHECKBOX_INDICATOR_CLASS_BY_VARIANT,
  CHECKBOX_STYLES,
} from "./styles/checkbox.styles";
import type { CheckboxProps } from "./types/checkbox.props";

export const Checkbox: React.FC<CheckboxProps> = (props) => {
  const { children, className, variant = CHECKBOX_VARIANT.DEFAULT, ...rest } = props;
  const itemBox = variant === CHECKBOX_VARIANT.ITEM && (
    <span aria-hidden="true" className={CHECKBOX_ITEM_BOX_CLASSES} />
  );

  return (
    <CheckboxPrimitive.Root className={cn(CHECKBOX_STYLES({ variant }), className)} {...rest}>
      {itemBox}
      {children}
      <CheckboxPrimitive.Indicator className={CHECKBOX_INDICATOR_CLASS_BY_VARIANT[variant]} data-slot="checkbox-indicator">
        <Check aria-hidden="true" className="size-3" strokeWidth={3} />
      </CheckboxPrimitive.Indicator>
    </CheckboxPrimitive.Root>
  );
};
